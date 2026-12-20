import './style.css';
import './app.css';
import { captureDraft, inspectDraft } from './operator-draft.mjs';

import {
  Ready,
  IsBenchmarkMode,
  Ping,
  CompleteBenchmark,
  StartPhotoSession,
  StartDemoPhotoSession,
  TriggerPhotoCapture,
  EndPhotoSession,
  StartCameraPreview,
  CurrentCameraPreviewStatus,
  StopCameraPreview,
  AcknowledgeCameraPreview,
  ReportCameraPreviewDecodeFailure,
  ContinuePhotoSession,
  RestartPhotoSession,
  CancelPhotoSession,
  DismissPhotoSession,
  OpenPhotoOutputFolder,
  ExportPhoto,
  ListExportablePhotos,
  RetryPhotoOutput,
  CurrentPhotoSession,
  ListInterruptedPhotoSessions,
  InspectPrinterAttempt,
  ResolvePrinterAttempt,
  ReconcileOrphanedPrinterLock,
  ContinueRecoveredPhotoSession,
  RestartRecoveredPhotoSession,
  RetryRecoveredPhotoOutput,
  OpenPhotoSessionFolder,
  GetPlayerSettings,
  GetCustomerFlowConfig,
  SavePlayerSettings,
  ListLANInterfaces,
  GetLANDeliverySelection,
  SaveLANDeliverySelection,
  GetLANListenerStatus,
  GetGuestPhotoDownload,
  SetLANListenerEnabled,
  GetSmbAdminStatus,
  GetSmbAdminInterfaces,
  SetSmbAdminEnabled,
  BrowseFrameConfig,
  BrowseFramePackage,
  ValidateFramePackage,
  InstallFramePackage,
  GetFramePackageState,
  ActivateFramePackage,
  GetPhotoSessionEditingOptions,
  PreviewPhotoSessionEdit,
  ConfirmPhotoSessionEdit,
  ContinueRecoveredPhotoEditing,
  RollbackActiveFrame,
  UninstallFramePackage,
  PreviewRetentionCleanup,
  ApplyRetentionCleanup,
  DiscardRetentionPreview,
  IsKioskMode,
  ToggleKioskMode,
  ExitKioskMode,
  AuthenticateOperator,
  OperatorSetupRequired,
  SetupOperatorPIN,
  LockOperatorMode,
  ExitPhotoBooth,
  TouchOperatorActivity,
  ChangeOperatorPIN,
} from '../wailsjs/go/main/App';
import { EventsOn } from '../wailsjs/runtime/runtime';

const root = document.querySelector('#app');
const appState = {
  currentView: 'idle',
  session: null,
  recoveryItems: [],
  exportablePhotos: [],
  bridge: null,
  benchmark: false,
  settings: null,
  customerFlow: null,
  lanInterfaces: [],
  lanSaving: false,
  lanSavedKey: '',
  lanListenerStatus: null,
  guestDownload: null,
  smbAdminInterfaces: [],
  smbAdminStatus: null,
  smbAdminBusy: false,
  framePackageCandidate: null,
  framePackageState: null,
  packageBusy: false,
  editing: {
    token: '',
    options: null,
    loading: false,
    busy: false,
    busyAction: '',
    frameID: '',
    filterID: '',
    selectedCaptureIDs: [],
    preview: null,
    previewRecipeKey: '',
    thumbnails: {},
    thumbnailRun: 0,
    error: '',
  },
  retentionPreview: null,
  retentionBusy: false,
  preview: {
    state: 'stopped',
    lastSequence: 0,
    firstFrameAt: null,
    lastFrameAt: null,
    frameGapSamples: [],
    framesReceived: 0,
    framesDecoded: 0,
    acknowledgements: 0,
    acknowledgementFailures: 0,
    decodeFailures: 0,
    ackLatencySamples: [],
    decodeLatencySamples: [],
  },
  kioskMode: false,
  operatorPin: '',
  operatorPinFirst: '',
  operatorSetupMode: false,
  operatorBusy: false,
  operatorMode: false,
  lastOperatorTouchAt: 0,
  operatorEntryTapCount: 0,
  operatorEntryTapTimer: null,
  cancelledDismissToken: '',
  timer: null,
  sessionPreview: { sequence: 0, latest: null, decoding: false },
};

root.innerHTML = `
  <div class="shell">
    <header class="topbar">
      <div id="operator-entry-gesture" class="brand-mark" aria-hidden="true"><span>PB</span></div>
      <div class="brand-copy">
        <div class="brand-name">PhotoBooth</div>
      </div>
      <div class="topbar-right"><span class="live-dot"></span> Local</div>
    </header>
    <div id="operator-auth-overlay" class="operator-auth-overlay hidden" role="dialog" aria-modal="true" aria-labelledby="operator-auth-title" aria-describedby="operator-auth-message">
      <div class="operator-auth-card">
        <div class="eyebrow accent">STATION MAINTENANCE</div>
        <h2 id="operator-auth-title">Operator access</h2>
        <p id="operator-auth-message">Enter the 8-digit station PIN to open settings.</p>
        <div id="operator-pin-dots" class="operator-pin-dots">○ ○ ○ ○ ○ ○ ○ ○</div>
        <div id="operator-auth-error" class="operator-auth-error hidden" role="alert"></div>
        <div id="operator-keypad" class="operator-keypad">
          <button type="button" data-pin-key="1">1</button><button type="button" data-pin-key="2">2</button><button type="button" data-pin-key="3">3</button>
          <button type="button" data-pin-key="4">4</button><button type="button" data-pin-key="5">5</button><button type="button" data-pin-key="6">6</button>
          <button type="button" data-pin-key="7">7</button><button type="button" data-pin-key="8">8</button><button type="button" data-pin-key="9">9</button>
          <button type="button" data-pin-action="clear">Clear</button><button type="button" data-pin-key="0">0</button><button type="button" data-pin-action="backspace" aria-label="Delete last digit">⌫</button>
        </div>
        <div class="operator-auth-actions">
          <button id="operator-auth-cancel" class="secondary-button" type="button">Cancel</button>
          <button id="operator-auth-submit" class="primary-button" type="button" disabled>Unlock settings</button>
        </div>
      </div>
    </div>
    <main>
      <section id="view-idle" class="view view-idle">
        <div class="idle-preview-wrapper">
          <div id="idle-camera-preview-stage" class="idle-camera-preview-stage">
            <canvas id="idle-camera-preview" role="img" aria-label="Live camera preview"></canvas>
            <div id="idle-camera-placeholder" class="idle-camera-placeholder">
              <div class="placeholder-text">Camera standby</div>
            </div>
            <div id="idle-preview-status" class="idle-preview-status" role="status">Starting camera…</div>
            <button id="retry-camera-preview" class="secondary-button hidden" type="button">Retry camera</button>
          </div>
          <div id="preview-telemetry" class="preview-telemetry" role="status" aria-live="off">PREVIEW_METRICS state=stopped frames_received=0 frames_decoded=0 acks=0 ack_failed=0 decode_failed=0 fps=0.00 ack_mean_ms=0.00 ack_p50_ms=0.00 ack_p95_ms=0.00 ack_max_ms=0.00</div>
        </div>
        <div class="idle-actions">
          <div id="home-settings-warning" class="home-settings-warning hidden" role="alert"></div>
          <div class="customer-ready-copy" aria-live="polite">
            <span class="welcome-kicker">YOUR MOMENT STARTS HERE</span>
            <strong id="customer-ready-title">Ready for your photos</strong>
            <span id="customer-ready-details">Preparing your booth...</span>
          </div>
          <div class="idle-buttons">
            <button id="start-session" class="primary-button">Take Photos</button>
            <button id="start-demo-session" class="secondary-button idle-secondary-button hidden">Demo</button>
          </div>
        </div>
      </section>
      <section id="view-settings" class="view view-settings hidden" aria-labelledby="settings-title">
        <div class="settings-card">
          <div class="settings-heading">
            <div>
              <div class="eyebrow accent">OPERATOR CONFIGURATION</div>
              <h2 id="settings-title">Station <span>settings.</span></h2>
              <p>These settings stay on this computer. Guest photos are never uploaded by this screen.</p>
            </div>
            <div class="settings-version">STATION SETTINGS</div>
          </div>
          <nav class="operator-nav" aria-label="Settings sections">
            <button type="button" data-settings-target="settings-capture">Photo session</button>
            <button type="button" data-settings-target="frame-packages-title">Frames</button>
            <button type="button" data-settings-target="export-title">Photos &amp; recovery</button>
            <button type="button" data-settings-target="operator-network">Network</button>
            <button type="button" data-settings-target="operator-security-title">Security</button>
            <button type="button" data-settings-target="retention-title">Data cleanup</button>
          </nav>
          <p id="operator-summary" class="operator-summary" role="status">Checking interrupted sessions…</p>
          <p class="operator-summary">Station settings are saved together. Network, frame packages, PIN, export and cleanup have their own actions.</p>
          <div id="network-draft-notice" class="settings-warning hidden" role="status">
            Unsaved LAN delivery settings were kept during automatic lock. Review the current network before restoring them; the HTTP risk must be acknowledged again.
            <div class="settings-actions">
              <button id="restore-network-draft" class="secondary-button" type="button">Review previous LAN edits</button>
              <button id="discard-network-draft" class="secondary-button" type="button">Discard previous LAN edits</button>
            </div>
          </div>
          <div id="maintenance-draft-notice" class="settings-warning hidden" role="status">
            Unsaved remote administration inputs were kept during automatic lock. Review the adapter and addresses before taking any action.
            <div class="settings-actions">
              <button id="restore-maintenance-draft" class="secondary-button" type="button">Review previous maintenance inputs</button>
              <button id="discard-maintenance-draft" class="secondary-button" type="button">Discard previous inputs</button>
            </div>
          </div>
          <div id="station-draft-conflict" class="settings-warning hidden" role="alert">
            Saved settings changed while you were away. Review the values below, then choose whether to apply or discard your previous unsaved edits.
            <ul id="station-draft-conflict-values"></ul>
            <div class="settings-actions">
              <button id="restore-station-draft" class="secondary-button" type="button">Apply previous edits</button>
              <button id="discard-station-draft" class="secondary-button" type="button">Discard previous edits</button>
            </div>
          </div>
          <div id="settings-warning" class="settings-warning hidden" role="alert"></div>
          <section class="operator-security-manager" aria-labelledby="operator-security-title">
            <div class="package-manager-heading">
              <div>
                <div class="eyebrow accent">OPERATOR SECURITY</div>
                <h3 id="operator-security-title">Change station PIN</h3>
                <p>Use your current 8-digit PIN to set a new one. The change returns the booth to Customer Mode.</p>
              </div>
            </div>
            <div id="operator-pin-change-warning" class="settings-warning hidden" role="alert"></div>
            <div class="settings-grid">
              <label class="settings-field">
                <span>Current PIN</span>
                <input id="operator-current-pin" type="password" inputmode="numeric" autocomplete="off" maxlength="8" pattern="[0-9]{8}" />
              </label>
              <label class="settings-field">
                <span>New PIN</span>
                <input id="operator-new-pin" type="password" inputmode="numeric" autocomplete="off" maxlength="8" pattern="[0-9]{8}" />
              </label>
              <label class="settings-field">
                <span>Confirm new PIN</span>
                <input id="operator-confirm-pin" type="password" inputmode="numeric" autocomplete="off" maxlength="8" pattern="[0-9]{8}" />
              </label>
            </div>
            <div class="settings-actions">
              <button id="change-operator-pin" class="secondary-button" type="button">Change PIN</button>
            </div>
          </section>
          <section id="export-panel" class="recovery-panel" aria-live="polite" aria-labelledby="export-title">
            <div class="recovery-panel-heading">
              <strong id="export-title">Export saved photos</strong>
              <button id="refresh-export-list" class="secondary-button" type="button">Refresh</button>
            </div>
            <p class="recovery-panel-note">Copy an already-saved JPEG to another folder or removable drive. Choose a new filename: export never overwrites an existing file, even if the system dialog offers to replace it. The local session stays unchanged.</p>
            <div id="export-list" class="recovery-list"></div>
          </section>
          <section id="recovery-panel" class="recovery-panel hidden" aria-live="polite" aria-labelledby="recovery-title">
            <div class="recovery-panel-heading">
              <strong id="recovery-title">Interrupted sessions</strong>
              <span>LOCAL RECOVERY</span>
            </div>
            <p class="recovery-panel-note">Only session metadata and saved JPEG headers were inspected. Nothing was resumed, rewritten or deleted.</p>
            <div id="recovery-list" class="recovery-list"></div>
          </section>
          <div id="settings-capture" class="settings-grid">
            <label class="settings-field">
              <span>Photos per session</span>
              <select id="settings-shot-count">
                <option value="1">1 photo</option><option value="2">2 photos</option><option value="3">3 photos</option>
                <option value="4">4 photos</option><option value="5">5 photos</option><option value="6">6 photos</option>
                <option value="7">7 photos</option><option value="8">8 photos</option><option value="9">9 photos</option>
                <option value="10">10 photos</option><option value="11">11 photos</option><option value="12">12 photos</option>
              </select>
              <small>This is the number of photos captured in a session. You can choose a frame with fewer slots and select your favourite photos afterwards.</small>
            </label>
            <label class="settings-field">
              <span>Timed session duration</span>
              <input id="settings-session-duration" type="text" value="1m" maxlength="32" spellcheck="false" />
              <small>Starts when the camera is ready. For example: 60s or 2m. Used when Photo Session is ON.</small>
            </label>
            <label class="settings-field">
              <span>Countdown per photo</span>
              <input id="settings-countdown" type="text" value="3s" maxlength="16" spellcheck="false" />
              <small>Use a duration such as 3s, 500ms, or 0s to disable.</small>
            </label>
            <label class="settings-field">
              <span>Delay between photos</span>
              <input id="settings-interval" type="text" value="1s" maxlength="16" spellcheck="false" />
              <small>Use 0s for no delay. Maximum duration is 5 minutes.</small>
            </label>
            <label class="settings-field">
              <span>Keep completed sessions (days)</span>
              <input id="settings-session-retention" type="number" min="0" max="3650" step="1" value="0" />
              <small>0 disables cleanup. Expired sessions include captures and rendered originals.</small>
            </label>
            <label class="settings-field">
              <span>Keep finalized local photos (days)</span>
              <input id="settings-output-retention" type="number" min="0" max="3650" step="1" value="0" />
              <small>0 disables cleanup. This policy is independent from session retention.</small>
            </label>
            <div class="settings-field frame-field">
              <label for="settings-frame-template">Starter frame templates</label>
              <select id="settings-frame-template"><option value="">Choose a built-in frame template?</option></select>
              <small>Choose a ready-to-use 3, 4 or 5 photo layout, or browse a custom frame JSON below.</small>
            </div>
            <div class="settings-field frame-field">
              <label for="settings-frame-path">Frame JSON file</label>
              <div class="frame-path-row">
                <input id="settings-frame-path" type="text" spellcheck="false" aria-describedby="settings-frame-help" />
                <button id="browse-frame" class="secondary-button" type="button">Browse…</button>
              </div>
              <small id="settings-frame-help">Select a built-in template above or a local schema-v1 frame JSON. The file is validated before saving.</small>
            </div>
          </div>
          <section class="module-settings" aria-labelledby="module-settings-title">
            <div class="package-manager-heading">
              <div>
                <div class="eyebrow accent">CUSTOMER FLOW</div>
                <h3 id="module-settings-title">Modules &amp; execution order</h3>
                <p>Enable or disable the supported customer-flow modules. Changes apply to new sessions after saving.</p>
              </div>
            </div>
            <ol class="module-flow-list">
              <li><span class="module-step">01</span><div><strong>Payment</strong><small>Unavailable until a trusted payment verifier is implemented.</small></div><label class="module-toggle"><input id="module-payment-enabled" type="checkbox" disabled /><span>OFF</span></label></li>
              <li><span class="module-step">02</span><div><strong>Photo Session</strong><small>ON uses the timed, customer-triggered session. OFF uses automatic fixed-count capture.</small></div><label class="module-toggle"><input id="module-photo-session-enabled" type="checkbox" /><span>ON</span></label></li>
              <li><span class="module-step">03</span><div><strong>Output Editing</strong><small>ON lets customers choose photos, frame and filter. OFF automatically composes with the active default frame.</small></div><label class="module-toggle"><input id="module-output-editing-enabled" type="checkbox" /><span>ON</span></label></li>
              <li><span class="module-step">04</span><div><strong>Save / Export</strong><small>Local save remains mandatory to protect completed customer sessions. Optional cloud and printer targets are configured separately.</small></div><label class="module-toggle"><input id="module-save-export-enabled" type="checkbox" checked disabled /><span>ON</span></label></li>
            </ol>
            <p class="settings-footnote">Payment is locked OFF until verification is supported. Local saving remains ON; optional LAN delivery is controlled separately below.</p>
          </section>
          <div class="settings-storage">
            <span>LOCAL CONFIG FILE</span>
            <code id="settings-config-path">Loading local settings…</code>
          </div>
          <div class="settings-actions">
            <span id="settings-save-status" class="settings-save-status" role="status">No unsaved station settings</span>
            <button id="cancel-settings" class="secondary-button" type="button">Return to booth</button>
            <button id="operator-exit-app" class="secondary-button" type="button">Exit application</button>
            <button id="save-settings" class="primary-button" type="button">Save settings <span aria-hidden="true">→</span></button>
          </div>
          <details id="operator-network" class="operator-advanced"><summary>Advanced network settings</summary>
          <section class="smb-admin-manager" aria-labelledby="lan-delivery-title">
            <div class="package-manager-heading">
              <div>
                <div class="eyebrow accent">CUSTOMER PHOTO DELIVERY</div>
                <h3 id="lan-delivery-title">LAN delivery network</h3>
                <p>Review and save the trusted guest network before starting the listener.</p>
              </div>
              <span id="lan-delivery-policy" class="settings-version">LOCAL ONLY</span>
            </div>
            <div id="lan-delivery-warning" class="settings-warning hidden" role="alert"></div>
            <div id="lan-delivery-status" class="smb-admin-status" role="status" aria-live="polite">Discovering eligible private network interfaces…</div>
            <div class="settings-grid smb-admin-fields">
              <label class="settings-field">
                <span>Booth network interface</span>
                <select id="lan-delivery-interface"><option value="">Refresh interfaces</option></select>
                <small>Active private IPv4 only. Virtual adapters may appear; select the network physically used by booth customers.</small>
              </label>
              <label class="settings-field">
                <span>Booth IPv4 address and trusted subnet</span>
                <input id="lan-delivery-address" type="text" readonly />
                <small id="lan-delivery-subnet">Select an interface to inspect its subnet.</small>
              </label>
              <label class="settings-field">
                <span>Link lifetime (minutes)</span>
                <input id="lan-link-expiry" type="number" min="1" max="1440" step="1" value="15" />
                <small>1–1440 minutes; default 15.</small>
              </label>
              <label class="settings-field">
                <span>Downloads per link</span>
                <input id="lan-download-limit" type="number" min="1" max="20" step="1" value="3" />
                <small>1–20 downloads; default 3.</small>
              </label>
            </div>
            <label class="settings-field smb-admin-remote-field">
              <span><input id="lan-delivery-http-risk" type="checkbox" /> I understand the HTTP risk on this trusted LAN.</span>
              <small>Downloads use a bearer link. Other participants on the same network may be able to observe traffic. Use a trusted, isolated customer network; do not use a public Wi-Fi network. HTTPS is not available in this initial station-hosted phase.</small>
            </label>
            <div class="settings-actions smb-admin-actions">
              <button id="refresh-lan-delivery" class="secondary-button" type="button">Refresh interfaces</button>
              <span class="smb-admin-action-spacer"></span>
              <button id="save-lan-delivery" class="primary-button" type="button" disabled>Save network selection</button>
              <button id="toggle-lan-listener" class="secondary-button" type="button" disabled>Start LAN listener</button>
            </div>
            <p class="settings-footnote">Starting applies a scoped firewall rule and opens TCP port 8765 for this app session. Windows or Ubuntu may request administrator approval when starting and stopping. Guests can scan a temporary QR code after their photo is saved.</p>
          </section>          <section class="smb-admin-manager" aria-labelledby="smb-admin-title">
            <div class="package-manager-heading">
              <div>
                <div class="eyebrow accent">WINDOWS SECURITY</div>
                <h3 id="smb-admin-title">Remote administration</h3>
                <p>SMB file sharing stays disabled by default. Enable it only for a specific trusted maintenance device; this never shares guest photos as a delivery feature.</p>
              </div>
              <span id="smb-admin-policy" class="settings-version">DEFAULT OFF</span>
            </div>
            <div id="smb-admin-warning" class="settings-warning hidden" role="alert"></div>
            <div id="smb-admin-status" class="smb-admin-status" role="status" aria-live="polite">Reading Windows SMB service, registry and firewall state…</div>
            <div class="settings-grid smb-admin-fields">
              <label class="settings-field">
                <span>Physical network adapter</span>
                <select id="smb-admin-interface">
                  <option value="">No physical adapter found</option>
                </select>
                <small>Only an active physical adapter with a Windows Private profile can be used.</small>
              </label>
              <label class="settings-field">
                <span>Booth local IPv4 address</span>
                <select id="smb-admin-local-address">
                  <option value="">Select an adapter first</option>
                </select>
              </label>
              <label class="settings-field smb-admin-remote-field">
                <span>Trusted maintenance-device IPv4 addresses</span>
                <textarea id="smb-admin-remote-addresses" rows="3" spellcheck="false" placeholder="192.168.1.20&#10;10.10.10.11"></textarea>
                <small>Enter explicit RFC1918 IPv4 addresses only, one per line or separated by commas. No wildcard, LocalSubnet, CIDR or public addresses.</small>
              </label>
            </div>
            <div class="settings-actions smb-admin-actions">
              <button id="refresh-smb-admin" class="secondary-button" type="button">Refresh status</button>
              <span class="smb-admin-action-spacer"></span>
              <button id="disable-smb-admin" class="secondary-button" type="button">Disable remote administration</button>
              <button id="enable-smb-admin" class="primary-button" type="button">Enable for trusted device</button>
            </div>
            <p class="settings-footnote">Changing this setting is machine-wide and requires Windows UAC approval. Enable opens TCP 445 only on the selected Private adapter and source allowlist; Disable turns off LanmanServer and restores inbound blocks. Existing custom SMB shares or active sessions cause the helper to stop without force-changing them.</p>
          </section>
          </details>
          <section class="package-manager" aria-labelledby="frame-packages-title">
            <div class="package-manager-heading">
              <div>
                <div class="eyebrow accent">LOCAL CONTENT LIBRARY</div>
                <h3 id="frame-packages-title">Frame packages</h3>
                <p>Install declarative .pbframe files offline. Validate before installing; activation creates a rollback point.</p>
              </div>
              <button id="rollback-frame" class="secondary-button" type="button" disabled>Roll back frame</button>
            </div>
            <div id="package-warning" class="settings-warning hidden" role="alert"></div>
            <div class="package-import">
              <label class="settings-field" for="frame-package-path">
                <span>Frame package file (.pbframe)</span>
                <div class="frame-path-row">
                  <input id="frame-package-path" type="text" spellcheck="false" placeholder="Choose a local .pbframe file" />
                  <button id="browse-frame-package" class="secondary-button" type="button">Browse…</button>
                </div>
              </label>
              <div class="package-import-actions">
                <button id="validate-frame-package" class="secondary-button" type="button">Validate package</button>
                <button id="install-frame-package" class="primary-button" type="button" disabled>Install locally</button>
              </div>
            </div>
            <div id="frame-package-candidate" class="package-candidate hidden" aria-live="polite"></div>
            <div class="package-library-header">
              <div>
                <strong>Installed frames</strong>
                <small id="active-frame-path">Reading active frame…</small>
              </div>
              <button id="refresh-frame-packages" class="text-button" type="button">Refresh</button>
            </div>
            <div id="frame-package-list" class="frame-package-list" aria-live="polite"></div>
            <p class="settings-footnote">Package v1 accepts a manifest, one frame definition, and optional preview PNG/JPEG or LICENSE.txt. It does not execute scripts, load themes/plugins or download remote assets.</p>
          </section>
          <section class="retention-manager" aria-labelledby="retention-title">
            <div class="package-manager-heading">
              <div>
                <div class="eyebrow accent">LOCAL DATA &amp; PRIVACY</div>
                <h3 id="retention-title">Review old local data</h3>
                <p>Saving a retention policy never deletes anything. Cleanup is always manual: preview exact candidates, review the list, then confirm once.</p>
              </div>
            </div>
            <div class="retention-actions">
              <button id="preview-retention" class="secondary-button" type="button">Preview cleanup</button>
              <span class="retention-safety-note">No automatic cleanup · No cloud upload · No secure erase</span>
            </div>
            <div id="retention-warning" class="settings-warning hidden" role="alert"></div>
            <div id="retention-preview" class="retention-preview hidden" aria-live="polite">
              <div id="retention-summary" class="retention-summary"></div>
              <div id="retention-candidates" class="retention-candidates"></div>
              <p id="retention-digest" class="retention-digest"></p>
              <div class="retention-actions">
                <button id="cancel-retention" class="secondary-button" type="button">Discard preview</button>
                <button id="apply-retention" class="primary-button" type="button" disabled>Apply reviewed cleanup</button>
              </div>
              <p class="settings-footnote">Apply permanently removes only the listed expired local session/output folders. This is not secure erasure; backups or filesystem snapshots may retain copies.</p>
            </div>
          </section>
          <p class="settings-footnote">Camera, payment, and media-delivery policies remain local/operator-managed. Cloud and payment modes are not enabled in this build.</p>
        </div>
      </section>
      <section id="view-capture" class="view view-capture hidden">
        <div class="capture-layout">
          <div class="camera-stage">
            <canvas id="session-camera-preview" class="session-camera-preview" aria-label="Live camera preview"></canvas>
            <img id="camera-shot-preview" class="camera-shot-preview hidden" alt="Latest captured photo" />
            <div id="camera-placeholder" class="camera-placeholder"><div class="placeholder-label">Preparing camera…</div></div>
            <div id="countdown" class="countdown">3</div>
            <div class="capture-progress" id="capture-progress" aria-hidden="true"></div>
            <div class="stage-footer"><span id="camera-mode-label">WEBCAM</span><span id="shot-counter">0 / 3</span></div>
          </div>
          <div class="capture-top-overlay">
            <div class="capture-hint" id="capture-hint" role="status">
              <p id="capture-message">Get ready</p>
              <small id="capture-mode-guidance" class="capture-mode-guidance">Preparing your photo session</small>
            </div>
            <div id="timed-controls" class="timed-controls hidden">
              <div id="timed-session-status" class="timed-session-status" role="status" aria-live="polite">Time remaining: --</div>
              <button id="trigger-photo" class="primary-button" type="button"><span class="shutter-icon" aria-hidden="true"></span><span>Take photo</span></button>
              <button id="end-photo-session" class="secondary-button" type="button">Choose photos <span aria-hidden="true">→</span></button>
            </div>
            <button id="cancel-session" class="secondary-button capture-cancel">Cancel</button>
          </div>
        </div>
      </section>
      <section id="view-editing" class="view view-editing hidden" aria-labelledby="editing-title">
        <div class="editing-heading">
          <div>
            <div class="eyebrow accent">YOUR PHOTOS</div>
            <h2 id="editing-title">Make your <span>photo.</span></h2>
            <p id="editing-description">Choose the photos and frame you want. Your originals stay unchanged.</p>
          </div>
          <div class="editing-count"><strong id="editing-selection-count">0 / 0</strong><span>PHOTO SLOTS</span></div>
        </div>
        <div class="editing-layout">
          <div class="editing-controls">
            <section class="editing-section" aria-labelledby="editing-gallery-title">
              <div class="editing-section-heading">
                <div><h3 id="editing-gallery-title">Choose your photos</h3><p>Tap a photo to add or remove it from the frame.</p></div>
                <span id="editing-gallery-count"></span>
              </div>
              <div id="editing-photo-grid" class="editing-photo-grid" aria-live="polite"></div>
            </section>
            <section class="editing-section" aria-labelledby="editing-frames-title">
              <div class="editing-section-heading">
                <div><h3 id="editing-frames-title">Choose a frame</h3><p>Frame examples use the original photo order without filters. Preview your selection to see your chosen photos and filter.</p></div>
              </div>
              <div id="editing-frame-list" class="editing-frame-list"></div>
            </section>
            <section class="editing-section" aria-labelledby="editing-filters-title">
              <div class="editing-section-heading">
                <div><h3 id="editing-filters-title">Choose a filter</h3><p>One look is applied consistently to every selected photo.</p></div>
              </div>
              <div id="editing-filter-list" class="editing-filter-list"></div>
            </section>
            <p id="editing-error" class="editing-error hidden" role="alert"></p>
            <button id="editing-retry-load" class="secondary-button hidden" type="button">Try loading photos again</button>
          </div>
          <aside class="editing-preview-panel" aria-labelledby="editing-preview-title">
            <div class="editing-preview-heading"><h3 id="editing-preview-title">Preview</h3><span>NOT SAVED YET</span></div>
            <div id="editing-preview-stage" class="editing-preview-stage">
              <img id="editing-preview-image" class="hidden" alt="Preview of your selected photos and frame" />
              <div id="editing-preview-placeholder"><strong>Your preview will appear here</strong><span>Choose your photos and frame, then preview your design.</span></div>
            </div>
            <p id="editing-preview-status" class="editing-preview-status" role="status">Original photos are kept safe until you confirm.</p>
            <div class="editing-actions">
              <button id="editing-preview-button" class="secondary-button" type="button" disabled>Preview selection</button>
              <button id="editing-confirm-button" class="primary-button" type="button" disabled>Confirm &amp; save</button>
            </div>
            <p class="editing-safe-note">Your selection is not final until you confirm. Previewing never changes or replaces your original photos.</p>
          </aside>
        </div>
      </section>
      <section id="view-failed" class="view view-failed hidden" aria-labelledby="failure-title">
        <div class="failure-card">
          <h2 id="failure-title">Camera disconnected</h2>
          <p id="failure-message" class="failure-message">Reconnect the camera to continue. Completed photos are kept.</p>
          <div class="recovery-progress">
            <div><span>Saved shots</span><strong id="failed-shot-count">0 / 3</strong></div>
            <div><span>Status</span><strong id="session-state">PAUSED</strong></div>
          </div>
          <div class="recovery-actions">
            <button id="continue-session" class="primary-button">Continue</button>
            <button id="restart-session" class="secondary-button">Start over</button>
            <button id="exit-failed-session" class="text-button">Back to home</button>
          </div>
        </div>
      </section>
      <section id="view-result" class="view view-result hidden">
        <div class="result-preview">
          <div class="result-strip-frame">
            <img id="final-photo" class="final-photo hidden" alt="Finished photo strip" />
            <div id="final-photo-placeholder" class="final-photo-placeholder"><div class="placeholder-text">Rendering…</div></div>
          </div>
        </div>
        <div class="result-copy">
          <div id="result-eyebrow" class="eyebrow">COMPLETE</div>
          <h2 id="result-heading">Photo saved</h2>
          <p id="result-message">Your photo strip is ready.</p>
          <div id="result-saved-badge" class="result-saved-badge">
            <span id="result-output-path">Saved locally on this booth</span>
          </div>
          <ul id="result-target-status" class="result-target-status hidden" aria-label="Photo delivery status"></ul>
          <div id="guest-download" class="guest-download hidden">
            <img id="guest-download-qr" alt="QR code to download your photo" />
            <div>
              <strong>Scan to download your photo</strong>
              <p>Connect your phone to the booth Wi-Fi. This download link expires.</p>
            </div>
          </div>
          <p id="guest-download-status" class="hidden" role="status"></p>
          <p id="retry-error" class="settings-warning hidden" role="alert"></p>
          <div class="result-actions">
            <button id="retry-save" class="secondary-button hidden" type="button">Retry save</button>
            <button id="new-session" class="primary-button">Done</button>
          </div>
        </div>
      </section>
    </main>
    <footer class="statusbar hidden" id="diagnostic-statusbar">
      <div class="status-left"><span class="status-pill"><i></i> WINDOWS PREVIEW</span><span id="bridge-ready">CONNECTING TO GO…</span></div>
      <div class="status-right"><span>STARTUP <b id="startup-ms">—</b></span><span>BRIDGE P95 <b id="bridge-p95">—</b></span><span>BUILD <b id="go-version">—</b></span></div>
    </footer>
  </div>
  <div id="toast" class="toast hidden" role="status" aria-live="polite" aria-atomic="true"></div>
  <div id="kiosk-hint" class="kiosk-hint hidden" role="status">OPERATOR MODE | ESC TO WINDOWED | F11 TO TOGGLE</div>
`;

const byId = (id) => document.getElementById(id);
// Put common capture controls first; maintenance sections follow their own actions.
document.querySelector('.package-manager').after(
  byId('export-panel'), byId('recovery-panel'), document.querySelector('.operator-security-manager')
);
const views = ['idle', 'capture', 'editing', 'failed', 'result', 'settings'];
function showView(name) {
  if (name !== 'result') clearGuestDownload();
  appState.currentView = name;
  for (const view of views) byId(`view-${view}`).classList.toggle('hidden', view !== name);
}

function hideGuestDownloadQR() {
  byId('guest-download').classList.add('hidden');
  byId('guest-download-qr').removeAttribute('src');
}

function clearGuestDownload() {
  if (!appState.guestDownload) return;
  window.clearTimeout(appState.guestDownload.expiryTimer);
  appState.guestDownload = null;
  hideGuestDownloadQR();
  byId('guest-download-status').classList.add('hidden');
}

async function loadGuestDownload(token) {
  if (appState.guestDownload?.token === token) return;
  clearGuestDownload();
  const request = { token, expiryTimer: null };
  appState.guestDownload = request;
  try {
    const download = await GetGuestPhotoDownload(token);
    if (!download || appState.guestDownload !== request) return;
    const remaining = Date.parse(download.expires_at) - Date.now();
    if (!(remaining > 0) || !download.qr_data_url?.startsWith('data:image/png;base64,')) return;
    byId('guest-download-qr').src = download.qr_data_url;
    byId('guest-download').classList.remove('hidden');
    request.expiryTimer = window.setTimeout(() => {
      if (appState.guestDownload !== request) return;
      hideGuestDownloadQR();
      const status = byId('guest-download-status');
      status.textContent = 'The phone download link has expired.';
      status.classList.remove('hidden');
    }, remaining);
  } catch {
    if (appState.guestDownload !== request) return;
    const status = byId('guest-download-status');
    status.textContent = 'Phone download is unavailable. Your photo is saved on this booth.';
    status.classList.remove('hidden');
  }
}
function showToast(message) {
  const node = byId('toast');
  node.textContent = message;
  node.classList.remove('hidden');
  window.setTimeout(() => node.classList.add('hidden'), 2400);
}
function bridgeStatus(message) { byId('bridge-ready').textContent = message; }

function pushMetricSample(samples, value) {
  samples.push(value);
  if (samples.length > 200) samples.shift();
}

function metricPercentile(samples, percentile) {
  if (!samples.length) return 0;
  const sorted = [...samples].sort((a, b) => a - b);
  const index = Math.min(sorted.length - 1, Math.ceil(percentile * sorted.length) - 1);
  return sorted[Math.max(0, index)];
}

function refreshPreviewTelemetry() {
  const preview = appState.preview;
  const elapsedSeconds = preview.firstFrameAt === null
    ? 0 : Math.max(0, (performance.now() - preview.firstFrameAt) / 1000);
  const ackSamples = preview.ackLatencySamples;
  const ackMean = ackSamples.length
    ? ackSamples.reduce((sum, value) => sum + value, 0) / ackSamples.length : 0;
  byId('preview-telemetry').textContent = [
    'PREVIEW_METRICS',
    `state=${preview.state}`,
    `frames_received=${preview.framesReceived}`,
    `frames_decoded=${preview.framesDecoded}`,
    `acks=${preview.acknowledgements}`,
    `ack_failed=${preview.acknowledgementFailures}`,
    `decode_failed=${preview.decodeFailures}`,
    `fps=${(elapsedSeconds > 0 ? preview.acknowledgements / elapsedSeconds : 0).toFixed(2)}`,
    `ack_mean_ms=${ackMean.toFixed(2)}`,
    `ack_p50_ms=${metricPercentile(ackSamples, 0.50).toFixed(2)}`,
    `ack_p95_ms=${metricPercentile(ackSamples, 0.95).toFixed(2)}`,
    `ack_max_ms=${(ackSamples.length ? Math.max(...ackSamples) : 0).toFixed(2)}`,
    `decode_p95_ms=${metricPercentile(preview.decodeLatencySamples, 0.95).toFixed(2)}`,
    `frame_gap_p95_ms=${metricPercentile(preview.frameGapSamples, 0.95).toFixed(2)}`,
    `frame_gap_max_ms=${(preview.frameGapSamples.length ? Math.max(...preview.frameGapSamples) : 0).toFixed(2)}`,
  ].join(' ');
}

function resetPreviewTelemetry() {
  appState.preview = {
    state: 'stopped',
    lastSequence: 0,
    firstFrameAt: null,
    lastFrameAt: null,
    frameGapSamples: [],
    framesReceived: 0,
    framesDecoded: 0,
    acknowledgements: 0,
    acknowledgementFailures: 0,
    decodeFailures: 0,
    ackLatencySamples: [],
    decodeLatencySamples: [],
  };
  refreshPreviewTelemetry();
}

function updateKioskMode(enabled) {
  appState.kioskMode = Boolean(enabled);
  byId('kiosk-hint').classList.toggle('hidden', !appState.kioskMode || !appState.operatorMode);
}

// F11 and kiosk Escape are always consumed by the application while it is
// fullscreen. Only an authenticated operator may change the window mode.
window.addEventListener('keydown', async (event) => {
  if (event.repeat || event.defaultPrevented) return;

  if (event.key === 'F11') {
    event.preventDefault();
    if (!appState.operatorMode) return;
    try {
      const enabled = await ToggleKioskMode();
      updateKioskMode(enabled);
      showToast(enabled
        ? 'Kiosk mode enabled. Press Esc to return to windowed mode.'
        : 'Returned to windowed mode.');
    } catch (error) {
      showToast(`Could not change kiosk mode: ${error}`);
    }
    return;
  }

  if (event.key === 'Escape' && appState.kioskMode) {
    event.preventDefault();
    if (!appState.operatorMode) return;
    try {
      const exited = await ExitKioskMode();
      updateKioskMode(exited ? false : await IsKioskMode());
    } catch (error) {
      showToast(`Could not exit kiosk mode: ${error}`);
    }
  }
}, true);

function updateCameraPreviewStatus(status) {
  if (!status) return;
  if (status.state === 'starting' && appState.preview.state === 'ready') {
    return;
  }
  appState.preview.state = status.state || 'unavailable';
  refreshPreviewTelemetry();
  const label = byId('idle-preview-status');
  const retry = byId('retry-camera-preview');
  const placeholder = byId('idle-camera-placeholder');
  const image = byId('idle-camera-preview');
  if (status.state === 'ready') {
    label.textContent = 'LIVE';
    label.classList.add('hidden');
    retry.classList.add('hidden');
    if (image && image.dataset.frameReady === 'true' && placeholder) {
      placeholder.classList.add('hidden');
    }
    return;
  }
  if (placeholder) placeholder.classList.remove('hidden');
  if (image) {
    image.width = 0;
    image.height = 0;
    image.dataset.frameReady = 'false';
  }
  label.classList.remove('hidden');
  label.textContent = status.state === 'starting' ? 'Connecting to camera…'
    : status.state === 'reconnecting' ? 'Reconnecting camera…'
    : status.state === 'disabled' ? 'Camera preview disabled.'
    : status.message || (status.state === 'stopping' ? 'Releasing camera…' : 'Camera preview unavailable.');
  retry.classList.toggle('hidden', !['unavailable', 'stalled'].includes(status.state));
}

function updateCameraPreviewFrame(frame) {
  if (!frame || !Number.isSafeInteger(frame.sequence) || !frame.data_url) return;
  if (appState.currentView !== 'idle') return;
  if (appState.preview.state === 'starting') {
    appState.preview.state = 'ready';
  }
  if (appState.preview.state !== 'ready') return;

  const receivedAt = performance.now();
  if (appState.preview.firstFrameAt === null) appState.preview.firstFrameAt = receivedAt;
  if (appState.preview.lastFrameAt !== null) {
    pushMetricSample(appState.preview.frameGapSamples, receivedAt - appState.preview.lastFrameAt);
  }
  appState.preview.lastFrameAt = receivedAt;
  appState.preview.framesReceived += 1;
  refreshPreviewTelemetry();

  const canvas = byId('idle-camera-preview');
  const stage = byId('idle-camera-preview-stage');
  const placeholder = byId('idle-camera-placeholder');
  if (!canvas) return;
  appState.preview.lastSequence = frame.sequence;

  // Decode one JPEG into a temporary ImageBitmap, copy it into the single
  // persistent canvas backing store, then explicitly close the bitmap before
  // acknowledging. This prevents the WebView from retaining a chain of image
  // elements/data-URL resources as each preview frame replaces the previous.
  void (async () => {
    let bitmap = null;
    try {
      const prefix = 'data:image/jpeg;base64,';
      if (!frame.data_url.startsWith(prefix)) {
        throw new Error('Preview frame did not contain a JPEG data URL.');
      }
      if (typeof createImageBitmap !== 'function') {
        throw new Error('This WebView does not support ImageBitmap decoding.');
      }

      const binary = atob(frame.data_url.slice(prefix.length));
      const bytes = new Uint8Array(binary.length);
      for (let index = 0; index < binary.length; index++) {
        bytes[index] = binary.charCodeAt(index);
      }
      bitmap = await createImageBitmap(new Blob([bytes], { type: 'image/jpeg' }));

      // Stop/Settings may have started while the asynchronous decode ran.
      // Close the decoded buffer without drawing or ACKing a stale frame.
      if (appState.currentView !== 'idle' ||
          appState.preview.state !== 'ready' ||
          appState.preview.lastSequence !== frame.sequence) {
        return;
      }

      // Keep the backing store stable when the camera resolution does not
      // change; resizing a canvas reallocates its pixel buffer.
      if (canvas.width !== bitmap.width || canvas.height !== bitmap.height) {
        canvas.width = bitmap.width;
        canvas.height = bitmap.height;
      }
      const context = canvas.getContext('2d', { alpha: false, desynchronized: true });
      if (!context) throw new Error('Could not create the preview canvas context.');
      context.drawImage(bitmap, 0, 0, bitmap.width, bitmap.height);
      bitmap.close();
      bitmap = null;
      canvas.dataset.frameReady = 'true';

      if (stage) stage.classList.remove('hidden');
      if (placeholder) placeholder.classList.add('hidden');
      byId('idle-preview-status').classList.add('hidden');
      byId('retry-camera-preview').classList.add('hidden');

      appState.preview.framesDecoded += 1;
      pushMetricSample(appState.preview.decodeLatencySamples, performance.now() - receivedAt);
      refreshPreviewTelemetry();

      try {
        await AcknowledgeCameraPreview(frame.sequence);
        appState.preview.acknowledgements += 1;
        pushMetricSample(appState.preview.ackLatencySamples, performance.now() - receivedAt);
      } catch {
        appState.preview.acknowledgementFailures += 1;
      }
      refreshPreviewTelemetry();
    } catch (error) {
      // A decode error is a failed frame, never an ACK. The backend's bounded
      // ACK timeout stops the pump rather than allowing a stale-frame backlog.
      if (appState.currentView === 'idle' &&
          appState.preview.state === 'ready' &&
          appState.preview.lastSequence === frame.sequence) {
        appState.preview.decodeFailures += 1;
        void ReportCameraPreviewDecodeFailure(frame.sequence).catch(() => {});
        refreshPreviewTelemetry();
        updateCameraPreviewStatus({
          state: 'unavailable',
          message: `The webcam preview frame could not be decoded: ${error}. Retry the camera preview.`
        });
      }
    } finally {
      if (bitmap) bitmap.close();
    }
  })();
}

async function ensureCameraPreview() {
  if (appState.currentView !== 'idle' || appState.benchmark || appState.preview.state === 'disabled') return;
  if (['stopped', 'stopping', 'unavailable', 'stalled'].includes(appState.preview.state)) {
    resetPreviewTelemetry();
  }
  try {
    const initial = await StartCameraPreview();
    const latest = await CurrentCameraPreviewStatus();
    updateCameraPreviewStatus(latest?.state ? latest : initial);
  } catch (error) {
    updateCameraPreviewStatus({ state: 'unavailable', message: `Could not start webcam preview: ${error}` });
  }
}

async function runBridgeBenchmark() {
  const count = 100;
  const roundTrips = [];
  for (let i = 1; i <= count; i++) {
    const start = performance.now();
    const result = await Ping(i);
    roundTrips.push(performance.now() - start);
    if (result !== i) {
      throw new Error(`Go bridge returned ${result} for sequence ${i}`);
    }
  }
  const sorted = [...roundTrips].sort((a, b) => a - b);
  const mean = roundTrips.reduce((sum, value) => sum + value, 0) / roundTrips.length;
  const p50 = sorted[Math.floor((sorted.length - 1) * 0.50)];
  const p95 = sorted[Math.floor((sorted.length - 1) * 0.95)];
  const startupMS = appState.bridge.startup_to_ready_ms;
  byId('bridge-p95').textContent = `${p95.toFixed(2)} ms`;
  bridgeStatus(`GO BRIDGE / ${count} CALLS MEASURED`);
  await CompleteBenchmark(roundTrips, startupMS);
  return { count, mean, p50, p95, startupMS };
}

function renderProgressDots(captured = 0, previews = [], total = appState.settings?.shot_count || appState.session?.total || 3) {
  const count = Math.max(1, Math.min(12, Number(total) || 3));
  const container = byId('capture-progress');
  if (!container) return;
  container.innerHTML = Array.from({ length: count }, (_, index) => {
    const n = index + 1;
    const state = n <= captured ? 'done' : n === captured + 1 ? 'active' : '';
    return `<div class="progress-dot ${state}" id="shot-dot-${n}" aria-label="Shot ${n} of ${count}" aria-pressed="${state !== ''}"></div>`;
  }).join('');
  for (let n = 1; n <= count; n++) {
    const dot = byId(`shot-dot-${n}`);
    if (dot && previews[n - 1]) {
      dot.classList.add('has-photo');
      dot.style.backgroundImage = `url("${previews[n - 1]}")`;
    }
  }
  const counter = byId('shot-counter');
  if (counter) counter.textContent = `Shot ${captured} / ${count}`;
}

function currentEditingFrame() {
  const editing = appState.editing;
  return editing.options?.frames?.find((frame) => frame.id === editing.frameID) || null;
}

function repeatPhotosNeeded(options) {
  return options?.captures?.length > 0 && options.frames.every((frame) => frame.slot_count > options.captures.length);
}

function fillPhotoSlots(ids, count) {
  if (!ids.length) return [];
  return Array.from({ length: count }, (_, index) => ids[index % ids.length]);
}

function editingRecipe() {
  const frame = currentEditingFrame();
  if (!frame) return null;
  return {
    schema_version: 1,
    selected_capture_ids: repeatPhotosNeeded(appState.editing.options)
      ? fillPhotoSlots(appState.editing.selectedCaptureIDs, frame.slot_count)
      : [...appState.editing.selectedCaptureIDs],
    using_legacy_frame: Boolean(frame.using_legacy_frame),
    ...(frame.using_legacy_frame ? {} : {
      frame_package_id: frame.id,
      frame_package_version: frame.version,
    }),
    frame_asset_file: frame.asset_file,
    frame_definition_sha256: frame.definition_sha256,
    frame_slot_count: frame.slot_count,
    filter_preset_ids: appState.editing.filterID ? [appState.editing.filterID] : [],
  };
}

function editingRecipeKey(recipe = editingRecipe()) {
  return recipe ? JSON.stringify(recipe) : '';
}

function setEditingError(message) {
  const node = byId('editing-error');
  node.textContent = message || '';
  node.classList.toggle('hidden', !message);
}

// Render one frame at a time, using session snapshots and the normal safe preview path.
// Cached thumbnails are illustrative: the main preview remains authoritative for the selection.
async function loadFrameThumbnails(token, options, run) {
  const editing = appState.editing;
  if (options.frozen) return;
  for (const frame of options.frames) {
    if (editing.token !== token || editing.thumbnailRun !== run || appState.currentView !== 'editing') return;
    if (options.captures.length < frame.slot_count && !repeatPhotosNeeded(options)) continue;
    const recipe = {
      schema_version: 1,
      selected_capture_ids: repeatPhotosNeeded(options)
        ? fillPhotoSlots(options.captures.map((photo) => photo.id), frame.slot_count)
        : options.captures.slice(0, frame.slot_count).map((photo) => photo.id),
      using_legacy_frame: Boolean(frame.using_legacy_frame),
      ...(frame.using_legacy_frame ? {} : { frame_package_id: frame.id, frame_package_version: frame.version }),
      frame_asset_file: frame.asset_file,
      frame_definition_sha256: frame.definition_sha256,
      frame_slot_count: frame.slot_count,
      filter_preset_ids: [],
    };
    try {
      const preview = await PreviewPhotoSessionEdit(token, recipe);
      if (editing.token !== token || editing.thumbnailRun !== run || appState.currentView !== 'editing') return;
      const image = new Image();
      image.src = preview.data_url;
      await image.decode();
      if (editing.token !== token || editing.thumbnailRun !== run || appState.currentView !== 'editing') return;
      const canvas = document.createElement('canvas');
      const scale = Math.min(1, 240 / Math.max(image.naturalWidth, image.naturalHeight));
      canvas.width = Math.max(1, Math.round(image.naturalWidth * scale));
      canvas.height = Math.max(1, Math.round(image.naturalHeight * scale));
      canvas.getContext('2d').drawImage(image, 0, 0, canvas.width, canvas.height);
      editing.thumbnails[frame.id] = canvas.toDataURL('image/jpeg', .8);
    } catch {
      if (editing.token !== token || editing.thumbnailRun !== run || appState.currentView !== 'editing') return;
      editing.thumbnails[frame.id] = '';
    }
    if (editing.token !== token || editing.thumbnailRun !== run || appState.currentView !== 'editing') return;
    const card = byId('editing-frame-list').querySelectorAll('button[data-frame-id]');
    for (const button of card) {
      if (button.dataset.frameId !== frame.id) continue;
      const thumbnail = button.querySelector('.editing-frame-thumbnail');
      if (editing.thumbnails[frame.id]) {
        const image = document.createElement('img');
        image.alt = '';
        image.src = editing.thumbnails[frame.id];
        thumbnail.replaceChildren(image);
      } else thumbnail.textContent = 'Preview unavailable';
    }
  }
}

function renderEditingView() {
  const editing = appState.editing;
  const options = editing.options;
  const photoGrid = byId('editing-photo-grid');
  const frameList = byId('editing-frame-list');
  const filterList = byId('editing-filter-list');
  const previewImage = byId('editing-preview-image');
  const previewPlaceholder = byId('editing-preview-placeholder');
  const frame = currentEditingFrame();
  const selected = new Set(editing.selectedCaptureIDs);
  const selectedSlots = editingRecipe()?.selected_capture_ids || [];
  const busy = editing.busy || editing.loading;
  const focused = document.activeElement;
  const focusKey = focused?.dataset?.photoId ? ['photoId', focused.dataset.photoId]
    : focused?.dataset?.frameId ? ['frameId', focused.dataset.frameId]
      : focused?.dataset?.filterId !== undefined ? ['filterId', focused.dataset.filterId] : null;
  photoGrid.replaceChildren();
  frameList.replaceChildren();
  filterList.replaceChildren();
  byId('editing-retry-load').classList.toggle('hidden', editing.loading || Boolean(options) || !editing.error);

  if (editing.loading || !options) {
    previewImage.removeAttribute('src');
    previewImage.classList.add('hidden');
    previewPlaceholder.classList.remove('hidden');
    byId('editing-description').textContent = editing.loading ? 'Preparing your photos…' : 'Your photos could not be loaded.';
    byId('editing-gallery-count').textContent = '';
    byId('editing-selection-count').textContent = '—';
    byId('editing-preview-status').textContent = editing.loading ? 'Checking your photos and available frames.' : 'Try loading again or ask the booth operator for help.';
    byId('editing-preview-button').disabled = true;
    byId('editing-confirm-button').disabled = true;
    return;
  }

  byId('editing-description').textContent = options.frozen
    ? 'Your confirmed selection is preserved. Preview and retry the same selection to finish saving.'
    : 'Choose the photos and frame you want. Your original photos stay unchanged.';
  byId('editing-gallery-count').textContent = options.captures.length + (options.captures.length === 1 ? ' photo' : ' photos');
  byId('editing-selection-count').textContent = (editingRecipe()?.selected_capture_ids.length || 0) + ' / ' + (frame ? frame.slot_count : 0);

  for (const photo of options.captures) {
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'editing-photo-card' + (selected.has(photo.id) ? ' is-selected' : '');
    button.dataset.photoId = photo.id;
    button.disabled = busy || options.frozen;
    button.setAttribute('aria-pressed', selected.has(photo.id) ? 'true' : 'false');
    const slots = selectedSlots.flatMap((id, index) => id === photo.id ? [index + 1] : []);
    const selectionLabel = slots.length ? 'Used in ' + (slots.length === 1 ? 'slot ' : 'slots ') + slots.join(', ') : 'Not selected';
    button.setAttribute('aria-label', 'Photo ' + photo.index + ', ' + selectionLabel);
    const image = document.createElement('img');
    const capturePreview = appState.session?.capture_previews?.[photo.index - 1] || '';
    if (capturePreview) image.src = capturePreview;
    image.alt = 'Captured photo ' + photo.index;
    const number = document.createElement('span');
    number.className = 'editing-photo-number';
    number.textContent = String(photo.index);
    const state = document.createElement('span');
    state.className = 'editing-photo-state';
    state.textContent = selected.has(photo.id) ? selectionLabel : 'Select';
    button.append(image, number, state);
    photoGrid.append(button);
  }

  const filterOptions = [{ id: '', name: 'Original' }, ...(options.filters || [])];
  for (const option of filterOptions) {
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'editing-filter-option' + (option.id === editing.filterID ? ' is-selected' : '');
    button.dataset.filterId = option.id;
    button.disabled = busy || options.frozen;
    button.setAttribute('aria-pressed', option.id === editing.filterID ? 'true' : 'false');
    button.textContent = option.name;
    filterList.append(button);
  }

  for (const option of options.frames) {
    const button = document.createElement('button');
    const compatible = options.captures.length >= option.slot_count || repeatPhotosNeeded(options);
    button.type = 'button';
    button.className = 'editing-frame-option' + (option.id === editing.frameID ? ' is-selected' : '');
    button.dataset.frameId = option.id;
    button.disabled = busy || options.frozen || !compatible;
    button.setAttribute('aria-pressed', option.id === editing.frameID ? 'true' : 'false');
    const thumbnail = document.createElement('span');
    thumbnail.className = 'editing-frame-thumbnail';
    thumbnail.setAttribute('aria-hidden', 'true');
    if (editing.thumbnails[option.id]) {
      const image = document.createElement('img');
      image.src = editing.thumbnails[option.id];
      image.alt = '';
      thumbnail.append(image);
    } else {
      thumbnail.textContent = compatible && !options.frozen && !(option.id in editing.thumbnails)
        ? 'Preparing preview…' : 'Preview unavailable';
    }
    const title = document.createElement('strong');
    title.textContent = option.name;
    const meta = document.createElement('span');
    meta.textContent = option.slot_count + (option.slot_count === 1 ? ' photo' : ' photos');
    const note = document.createElement('small');
    note.textContent = compatible
      ? (repeatPhotosNeeded(options) ? (option.id === editing.frameID ? 'Selected · photos repeat to fill this frame' : 'Photos repeat to fill this frame') : (option.id === editing.frameID ? 'Selected' : 'Tap to choose'))
      : 'Needs ' + option.slot_count + ' photos; only ' + options.captures.length + ' available';
    const details = document.createElement('span');
    details.className = 'editing-frame-details';
    details.append(title, meta, note);
    button.append(thumbnail, details);
    frameList.append(button);
  }

  const recipe = editingRecipe();
  const exactSelection = Boolean(frame && recipe && recipe.selected_capture_ids.length === frame.slot_count);
  const previewMatches = exactSelection && editing.preview && editing.previewRecipeKey === editingRecipeKey(recipe);
  if (previewMatches) {
    previewImage.src = editing.preview.data_url;
    previewImage.classList.remove('hidden');
    previewPlaceholder.classList.add('hidden');
    byId('editing-preview-status').textContent = 'Your preview is ready. Nothing has been saved yet.';
  } else {
    previewImage.removeAttribute('src');
    previewImage.classList.add('hidden');
    previewPlaceholder.classList.remove('hidden');
    byId('editing-preview-status').textContent = exactSelection
      ? 'Preview your current selection before confirming.'
      : repeatPhotosNeeded(options)
        ? 'Select at least one photo. Selected photos will repeat to fill this frame.'
        : 'Select exactly ' + (frame ? frame.slot_count : 0) + ' photos for this frame.';
  }
  byId('editing-preview-button').disabled = busy || !exactSelection;
  byId('editing-preview-button').textContent = editing.busyAction === 'preview' ? 'Preparing preview…' : 'Preview selection';
  byId('editing-confirm-button').disabled = busy || !previewMatches;
  byId('editing-confirm-button').textContent = editing.busyAction === 'save' ? 'Saving your photo…' : 'Confirm & save';
  if (options.frozen) {
    for (const button of photoGrid.querySelectorAll('button')) button.disabled = true;
    for (const button of frameList.querySelectorAll('button')) button.disabled = true;
  }
  if (focusKey && !busy) {
    const [key, value] = focusKey;
    const selector = key === 'photoId' ? '[data-photo-id]' : key === 'frameId' ? '[data-frame-id]' : '[data-filter-id]';
    const replacement = [...document.querySelectorAll(selector)].find((button) => button.dataset[key] === value && !button.disabled);
    replacement?.focus({ preventScroll: true });
  }
}

async function loadEditingOptions(force = false) {
  const token = appState.session?.token || '';
  if (!token) return;
  const editing = appState.editing;
  if (editing.loading || (!force && editing.options && editing.token === token)) {
    renderEditingView();
    return;
  }
  if (editing.token !== token) {
    Object.assign(editing, {
      token, options: null, frameID: '', filterID: '', selectedCaptureIDs: [],
      preview: null, previewRecipeKey: '', error: '', busyAction: '', thumbnails: {}, thumbnailRun: editing.thumbnailRun + 1,
    });
  }
  editing.loading = true;
  editing.error = '';
  setEditingError('');
  renderEditingView();
  try {
    if (force) {
      const current = await CurrentPhotoSession();
      if (current?.token !== token || current.state !== 'editing') throw new Error('the editing session is no longer current');
      appState.session = current;
    }
    const options = await GetPhotoSessionEditingOptions(token);
    const previews = appState.session?.capture_previews || [];
    if (previews.length < options.captures.length ||
        options.captures.some((photo) => !previews[photo.index - 1])) {
      throw new Error('one or more original photo previews are unavailable');
    }
    editing.options = options;
    if (options.frozen && options.frozen_recipe) {
      editing.frameID = options.frozen_recipe.using_legacy_frame
        ? 'legacy-default' : options.frozen_recipe.frame_package_id;
      editing.selectedCaptureIDs = [...options.frozen_recipe.selected_capture_ids];
      editing.filterID = options.frozen_recipe.filter_preset_ids?.[0] || '';
    } else {
      editing.frameID = options.default_frame_id;
      editing.filterID = options.default_filter_id || '';
      const frame = options.frames.find((item) => item.id === editing.frameID);
      editing.selectedCaptureIDs = options.captures.slice(0, frame ? frame.slot_count : 0).map((item) => item.id);
    }
  } catch (error) {
    editing.error = 'Your photos or frame settings could not be loaded safely. Please ask the booth operator for help.';
    setEditingError(editing.error);
  } finally {
    editing.loading = false;
    renderEditingView();
    if (editing.options && editing.token === token && !Object.keys(editing.thumbnails).length) {
      void loadFrameThumbnails(token, editing.options, ++editing.thumbnailRun);
    }
    if (force && editing.options && editing.token === token && appState.currentView === 'editing') {
      byId('editing-preview-button').focus({ preventScroll: true });
    }
  }
}

function chooseEditingFrame(frameID) {
  const editing = appState.editing;
  if (editing.busy || editing.options?.frozen) return;
  const frame = editing.options?.frames?.find((item) => item.id === frameID);
  if (!frame || (editing.options.captures.length < frame.slot_count && !repeatPhotosNeeded(editing.options))) return;
  editing.frameID = frameID;
  const retained = editing.selectedCaptureIDs.slice(0, frame.slot_count);
  for (const photo of editing.options.captures) {
    if (retained.length >= frame.slot_count) break;
    if (!retained.includes(photo.id)) retained.push(photo.id);
  }
  editing.selectedCaptureIDs = retained;
  editing.preview = null;
  editing.previewRecipeKey = '';
  setEditingError('');
  renderEditingView();
}

function chooseEditingFilter(filterID) {
  const editing = appState.editing;
  if (editing.busy || editing.options?.frozen) return;
  if (filterID && !(editing.options?.filters || []).some((item) => item.id === filterID)) return;
  editing.filterID = filterID;
  editing.preview = null;
  editing.previewRecipeKey = '';
  setEditingError('');
  renderEditingView();
}

function toggleEditingPhoto(photoID) {
  const editing = appState.editing;
  const frame = currentEditingFrame();
  if (editing.busy || editing.options?.frozen || !frame) return;
  const selected = [...editing.selectedCaptureIDs];
  const index = selected.indexOf(photoID);
  if (index >= 0) {
    selected.splice(index, 1);
  } else {
    if (selected.length >= frame.slot_count) {
      showToast('This frame uses ' + frame.slot_count + ' photos. Remove a photo before choosing another.');
      return;
    }
    selected.push(photoID);
  }
  editing.selectedCaptureIDs = selected;
  editing.preview = null;
  editing.previewRecipeKey = '';
  setEditingError('');
  renderEditingView();
}

async function previewEditingSelection() {
  const editing = appState.editing;
  const recipe = editingRecipe();
  if (!recipe || recipe.selected_capture_ids.length !== recipe.frame_slot_count || editing.busy) return;
  editing.busy = true;
  editing.busyAction = 'preview';
  editing.preview = null;
  editing.previewRecipeKey = '';
  setEditingError('');
  renderEditingView();
  try {
    const preview = await PreviewPhotoSessionEdit(appState.session.token, recipe);
    editing.preview = preview;
    editing.previewRecipeKey = editingRecipeKey(recipe);
  } catch (error) {
    setEditingError('We could not create this preview. Check your photo selection and ask the booth operator if the problem continues.');
  } finally {
    editing.busy = false;
    editing.busyAction = '';
    renderEditingView();
  }
}

async function confirmEditingSelection() {
  const editing = appState.editing;
  const recipe = editingRecipe();
  if (!recipe || editing.busy || editing.previewRecipeKey !== editingRecipeKey(recipe)) return;
  editing.busy = true;
  editing.busyAction = 'save';
  setEditingError('');
  renderEditingView();
  try {
    const finalized = await ConfirmPhotoSessionEdit(appState.session.token, recipe);
    editing.busy = false;
    editing.busyAction = '';
    updatePhotoSession(finalized);
  } catch (error) {
    try {
      updatePhotoSession(await CurrentPhotoSession());
      await loadEditingOptions(true);
    } catch {}
    editing.busy = false;
    editing.busyAction = '';
    setEditingError('Your photos are still safe. If your selection was already confirmed, the same selection is preserved and can be retried.');
    renderEditingView();
  }
}

function updateSessionCameraPreviewFrame(frame) {
  if (!frame || !Number.isSafeInteger(frame.sequence) || !frame.data_url || frame.sequence <= appState.sessionPreview.sequence) return;
  appState.sessionPreview.sequence = frame.sequence;
  appState.sessionPreview.latest = frame;
  if (appState.sessionPreview.decoding) return;
  appState.sessionPreview.decoding = true;
  void (async () => {
    try {
      while (appState.sessionPreview.latest && appState.currentView === 'capture') {
        const next = appState.sessionPreview.latest;
        appState.sessionPreview.latest = null;
        const prefix = 'data:image/jpeg;base64,';
        if (!next.data_url.startsWith(prefix) || typeof createImageBitmap !== 'function') continue;
        const binary = atob(next.data_url.slice(prefix.length));
        const bytes = new Uint8Array(binary.length);
        for (let index = 0; index < binary.length; index++) bytes[index] = binary.charCodeAt(index);
        const bitmap = await createImageBitmap(new Blob([bytes], { type: 'image/jpeg' }));
        try {
          if (appState.currentView !== 'capture') continue;
          const canvas = byId('session-camera-preview');
          if (canvas.width !== bitmap.width || canvas.height !== bitmap.height) {
            canvas.width = bitmap.width;
            canvas.height = bitmap.height;
          }
          const context = canvas.getContext('2d', { alpha: false, desynchronized: true });
          if (context) context.drawImage(bitmap, 0, 0, bitmap.width, bitmap.height);
          canvas.dataset.frameReady = 'true';
          byId('camera-placeholder').classList.add('hidden');
        } finally {
          bitmap.close();
        }
      }
    } catch (error) {
      console.warn('Session camera preview frame could not be decoded:', error);
    } finally {
      appState.sessionPreview.decoding = false;
      if (appState.sessionPreview.latest && appState.currentView === 'capture') {
        updateSessionCameraPreviewFrame(appState.sessionPreview.latest);
      }
    }
  })();
}
function renderCustomerOutputTargets(targets) {
  const list = byId('result-target-status');
  list.replaceChildren();
  const entries = Array.isArray(targets) ? targets : [];
  for (const target of entries) {
    let label = '';
    let detail = '';
    let state = 'neutral';
    if (target.name === 'local-storage') {
      label = 'Local copy';
      if (target.status === 'succeeded') {
        detail = 'Saved on this booth.';
        state = 'success';
      } else if (['failed', 'cancelled', 'timed_out'].includes(target.status)) {
        detail = 'Could not save locally. The booth operator can retry without taking the photos again.';
        state = 'warning';
      }
    } else if (target.name === 'printer') {
      label = 'Printer';
      if (target.status === 'queued') {
        detail = 'The print job was sent to the printer queue. Paper output is not yet confirmed.';
        state = 'success';
      } else if (['failed', 'cancelled', 'timed_out'].includes(target.status)) {
        detail = 'The print could not be confirmed. Please ask the booth operator for help.';
        state = 'warning';
      }
    }
    if (!label || !detail) continue;
    const item = document.createElement('li');
    item.className = `result-target-${state}`;
    const title = document.createElement('strong');
    title.textContent = label;
    const description = document.createElement('span');
    description.textContent = detail;
    item.append(title, description);
    list.append(item);
  }
  list.classList.toggle('hidden', list.children.length === 0);
}

function updatePhotoSession(session) {
  if (!session) return;
  if (appState.session?.token !== session.token) {
    appState.sessionPreview.sequence = 0;
    appState.sessionPreview.latest = null;
    const previewCanvas = byId('session-camera-preview');
    if (previewCanvas) {
      previewCanvas.width = 0;
      previewCanvas.height = 0;
      previewCanvas.dataset.frameReady = 'false';
    }
    byId('camera-placeholder')?.classList.remove('hidden');
  }
  appState.session = session;
  const captured = session.captured || 0;
  const previews = session.capture_previews || [];
  const totalCount = session.total || appState.settings?.shot_count || 3;
  renderProgressDots(captured, previews, totalCount);
  if (session.state === 'editing' || session.state === 'rendering') {
    showView('editing');
    if (session.state === 'rendering') {
      appState.editing.busy = true;
      appState.editing.busyAction = 'save';
      byId('editing-preview-status').textContent = session.message || 'Rendering your confirmed photo?';
      renderEditingView();
    } else {
      appState.editing.busy = false;
      appState.editing.busyAction = '';
      void loadEditingOptions();
    }
    return;
  }
  byId('camera-mode-label').textContent = session.demo_mode ? 'DEMO CAMERA' : 'WEBCAM';
  const timedActive = Boolean(session.timed_photo_session);
  const quotaReached = timedActive && session.state === 'capturing' && captured >= totalCount;
  const countdown = Number(session.countdown_seconds) || 0;
  const readyMessage = ['Your photo session is ready. Tap Take photo when you are ready.', 'You can take another photo when you are ready.'].includes(session.message);
  byId('capture-message').textContent = quotaReached ? 'All photos taken!'
    : timedActive && session.state === 'capturing' && countdown === 0 && readyMessage ? 'Ready when you are'
      : session.message || 'Preparing session…';
  const outputEditing = appState.customerFlow?.output_editing !== false;
  byId('end-photo-session').textContent = outputEditing ? 'Choose photos →' : 'Finish session →';
  byId('timed-controls').classList.toggle('hidden', !timedActive);
  byId('cancel-session').classList.toggle('hidden', timedActive);
  byId('trigger-photo').disabled = !timedActive || session.state !== 'capturing' || captured >= totalCount || Number(session.timer_remaining_seconds) <= 0 || Number(session.countdown_seconds) > 0;
  // Mirror the backend rule: without editing, every configured capture is required.
  byId('end-photo-session').disabled = !timedActive || session.state !== 'capturing' || Number(session.timer_remaining_seconds) <= 0 || (!outputEditing && captured < totalCount);
  const guidance = byId('capture-mode-guidance');
  if (timedActive) {
    const remaining = Math.max(0, Number(session.timer_remaining_seconds) || 0);
    byId('timed-session-status').textContent = `Time remaining: ${Math.floor(remaining / 60)}:${String(remaining % 60).padStart(2, '0')} · ${captured}/${totalCount} photos`;
    guidance.textContent = session.state !== 'capturing' ? ''
      : captured >= totalCount
      ? (outputEditing ? 'Your photos are ready to choose.' : 'Your photos are ready. Finish your session to continue.')
      : countdown > 0 ? 'Hold your pose!'
      : outputEditing
        ? 'Tap the shutter to take a photo.'
        : 'Take all your photos to continue.';
  } else {
    guidance.textContent = captured >= totalCount
      ? 'All photos captured. Preparing your photo automatically.'
      : session.state === 'capturing'
        ? `Automatic capture is in progress. Please stay ready for each photo (${captured} of ${totalCount}).`
        : `Preparing automatic capture of ${totalCount} photos.`;
  }
  const countdownEl = byId('countdown');
  countdownEl.classList.remove('countdown-done');
  const seconds = Number(session.countdown_seconds) || 0;
  if (seconds > 0) {
    countdownEl.textContent = String(Math.ceil(seconds));
    countdownEl.classList.remove('countdown-hidden');
  } else {
    countdownEl.classList.add('countdown-hidden');
  }

  const latestPreview = captured > 0 ? previews[captured - 1] : '';
  if (latestPreview && byId('camera-shot-preview').dataset.shotCount !== String(captured)) {
    const still = byId('camera-shot-preview');
    still.dataset.shotCount = String(captured);
    still.src = latestPreview;
    still.classList.remove('hidden');
    window.setTimeout(() => still.classList.add('hidden'), 650);
  }
  if (byId('session-camera-preview').dataset.frameReady === 'true') {
    byId('camera-placeholder').classList.add('hidden');
  }

  const outputNeedsRetry = Boolean(session.output_retry_available);

  if (session.state === 'completed' || session.state === 'partial_success' || outputNeedsRetry) {
    const retrying = Boolean(session.output_retrying);
    const saved = Boolean(session.output_saved);
    byId('result-heading').textContent = saved ? 'Photo saved' : 'Photo ready';
    byId('result-eyebrow').textContent = saved ? 'COMPLETE' : (outputNeedsRetry ? 'SAVE FAILED' : 'COMPLETE');
    byId('result-message').textContent = session.message || 'Your photo strip is ready.';
    const badge = byId('result-saved-badge');
    const pathText = byId('result-output-path');
    if (saved) {
      pathText.textContent = 'Saved locally on this booth';
    } else if (outputNeedsRetry) {
      pathText.textContent = 'Local save needs retry';
    } else {
      pathText.textContent = 'Saved locally';
    }
    if (badge) badge.classList.remove('hidden');
    renderCustomerOutputTargets(session.output_targets);
    byId('retry-save').classList.toggle('hidden', !outputNeedsRetry);
    byId('retry-save').disabled = retrying;
    byId('retry-save').textContent = retrying ? 'Saving…' : 'Retry local save';
    byId('new-session').disabled = retrying;
    byId('final-photo').classList.toggle('hidden', !session.preview_data_url);
    byId('final-photo-placeholder').classList.toggle('hidden', Boolean(session.preview_data_url));
    if (session.preview_data_url) byId('final-photo').src = session.preview_data_url;
    showView('result');
    if (saved && !retrying && session.token) void loadGuestDownload(session.token);
    else clearGuestDownload();
    return;
  }

  byId('retry-save').classList.add('hidden');
  renderCustomerOutputTargets([]);
  byId('new-session').disabled = false;
  if (session.state === 'failed' || session.state === 'timed_out') {
    byId('failure-message').textContent = session.message || 'The session failed. Please ask the booth operator for help.';
    byId('failed-shot-count').textContent = `${captured} / ${totalCount}`;
    byId('continue-session').disabled = captured >= totalCount;
    byId('continue-session').textContent = captured > 0 ? 'Continue after reconnecting' : 'Retry camera connection';
    byId('restart-session').textContent = 'Start a fresh session';
    showView('failed');
    return;
  }

  if (session.state === 'cancelled') {
    // The host remains in the terminal state until explicitly dismissed.
    // Starting preview before that transition fails and leaves the camera stopped.
    if (session.token && appState.cancelledDismissToken !== session.token) {
      const token = session.token;
      appState.cancelledDismissToken = token;
      void DismissPhotoSession(token).then((idle) => {
        if (appState.cancelledDismissToken === token && appState.session?.token === token) updatePhotoSession(idle);
        showToast('Session cancelled. Any completed photos remain in the session folder.');
      }).catch((error) => {
        appState.cancelledDismissToken = '';
        showToast('Could not return to the start screen: ' + error);
      });
    }
    return;
  }

  if (session.state === 'idle') {
    showView('idle');
    void ensureCameraPreview();
    return;
  }
  showView('capture');
}

function recoveryActionButton(label, className, onClick) {
  const button = document.createElement('button');
  button.type = 'button';
  button.className = className;
  button.textContent = label;
  button.addEventListener('click', onClick);
  return button;
}

function renderRecoveryPanel(items = appState.recoveryItems) {
  byId('operator-summary').textContent = items.length
    ? `${items.length} session${items.length === 1 ? '' : 's'} available for review. Open Photos & recovery below.`
    : 'No sessions currently need recovery review. Saved photos are available below.';
  const panel = byId('recovery-panel');
  const list = byId('recovery-list');
  list.replaceChildren();
  panel.classList.toggle('hidden', !items.length);
  if (!items.length) return;

  for (const item of items) {
    const card = document.createElement('article');
    card.className = 'recovery-card';
    const header = document.createElement('div');
    header.className = 'recovery-card-header';
    const title = document.createElement('strong');
    title.textContent = `Session ${String(item.session_id || '').slice(0, 8)}…`;
    const status = document.createElement('span');
    status.className = `recovery-status recovery-status-${item.status || 'inspect_only'}`;
    const latestPrint = Array.isArray(item.print_attempts) && item.print_attempts.length
      ? item.print_attempts[item.print_attempts.length - 1]
      : item.print_lock
        ? { ...item.print_lock, status: 'uncertain', job_id: '' }
        : null;
    const latestResolution = latestPrint && Array.isArray(item.print_resolutions)
      ? item.print_resolutions.find((resolution) => resolution.attempt_id === latestPrint.attempt_id)
      : null;
    let lastInspection = null;
    if (latestResolution?.decision === 'printed') {
      status.textContent = 'PRINT CONFIRMED BY OPERATOR';
    } else if (latestResolution?.decision === 'not_printed') {
      status.textContent = 'NOT PRINTED · RESOLVED (RETRY STILL EXPLICIT)';
    } else if (latestResolution?.decision === 'unknown') {
      status.textContent = 'CLOSED · PRINT OUTCOME UNKNOWN';
    } else if (item.print_lock_present && item.print_lock_owner === 'active') {
      status.textContent = 'PRINTER SUBMISSION ACTIVE · DO NOT RECONCILE';
    } else if (item.print_lock_present && item.print_lock_owner === 'orphaned') {
      status.textContent = 'PRINTER PROCESS EXITED · RECONCILIATION AVAILABLE';
    } else if (item.print_lock_present && item.print_lock_owner === 'unverifiable') {
      status.textContent = 'LOCK OWNER UNVERIFIABLE · INSPECT ONLY';
    } else if (item.print_lock_present || latestPrint?.status === 'submitting' || latestPrint?.status === 'uncertain') {
      status.textContent = 'PRINT OUTCOME UNCERTAIN · DO NOT RETRY';
    } else if (latestPrint?.status === 'queued') {
      status.textContent = 'PRINT QUEUED · NOT PHYSICALLY CONFIRMED';
    } else if (latestPrint?.status === 'failed') {
      status.textContent = 'PRINT REJECTED BEFORE QUEUE';
    } else {
      status.textContent = item.status === 'resume_available'
        ? 'CONTINUE AVAILABLE'
        : item.status === 'output_pending'
          ? 'LOCAL SAVE PENDING'
          : item.status === 'finalized'
            ? 'PHOTO SAVED'
            : item.status === 'editing_pending'
              ? 'CUSTOMER EDIT PENDING'
              : item.status === 'timed_session_interrupted'
                ? 'TIMED SESSION INTERRUPTED'
                : 'INSPECT ONLY';
    }
    header.append(title, status);

    const completed = Number(item.completed_shots || 0);
    const expected = Number(item.expected_shots || item.manifest?.expected_shots || 0);
    const summary = document.createElement('p');
    if (item.status === 'resume_available') {
      summary.textContent = completed >= expected
        ? `All ${expected} photos are preserved. Continue will render and save them without opening the camera.`
        : `${completed} of ${expected || '?'} photos are preserved. Continue captures only the remaining shots.`;
    } else if (item.status === 'output_pending') {
      summary.textContent = `${completed} captured photos and the rendered image are preserved. Retry only the local save; no camera or re-render is needed.`;
    } else if (item.status === 'finalized') {
      summary.textContent = 'The local photo was saved. Review the printer information below; a queued job is not confirmation that paper was produced.';
    } else if (item.status === 'editing_pending') {
      summary.textContent = completed + ' captured photos are preserved. Continue editing restores the customer gallery without reopening the camera, rendering or publishing output.';
    } else if (item.status === 'timed_session_interrupted') {
      summary.textContent = completed + ' committed photos are preserved. Recovering them closes the interrupted timer permanently and opens the gallery; no camera, new capture, render or output will start.';
    } else {
      summary.textContent = item.reason || 'This session is not safe to resume automatically. Its original files have been left untouched.';
    }

    let printNote = null;
    if (item.print_lock_present || latestPrint) {
      printNote = document.createElement('div');
      if (latestResolution) {
        printNote.textContent = 'Operator decision: ' + latestResolution.decision +
          '. Queue found during the recorded check: ' + (latestResolution.queue_found ? 'yes' : 'no') +
          '. Note: ' + latestResolution.note;
      } else if (item.print_lock_present && item.print_lock_owner === 'active') {
        printNote.textContent = 'A live Windows kernel lease still protects this printer submission. Queue inspection is read-only; do not reconcile or retry while the owner is active.';
      } else if (item.print_lock_present && item.print_lock_owner === 'orphaned') {
        printNote.textContent = 'Windows no longer reports an active holder for this versioned kernel lease. Reconciliation will atomically claim it, record the attempt as uncertain if needed, and remove the lock. It does not inspect or resubmit the print job.';
      } else if (item.print_lock_present && item.print_lock_owner === 'unverifiable') {
        printNote.textContent = 'This lock predates kernel leases or the platform cannot verify its owner. It is inspect-only and will not be removed automatically.';
      } else if (item.print_lock_present || latestPrint?.status === 'submitting' || latestPrint?.status === 'uncertain') {
        printNote.textContent = 'Printer outcome is uncertain. Do not submit another copy automatically. Inspect the Windows printer queue using this document name before any manual decision.';
      } else if (latestPrint?.status === 'queued') {
        printNote.textContent = `Windows accepted job ${latestPrint.job_id || '(job ID unavailable)'} on ${latestPrint.queue_name || 'the configured queue'}. This does not confirm physical printing.`;
      } else if (latestPrint?.status === 'failed') {
        printNote.textContent = `The last attempt was rejected before queue acceptance: ${latestPrint.error || 'no error detail recorded'}.`;
      }
      printNote.className = 'recovery-print-note';
      summary.append(printNote);
    }
    if (Array.isArray(item.print_attempts) && item.print_attempts.length) {
      const resolutionByAttempt = new Map((item.print_resolutions || [])
        .map((resolution) => [resolution.attempt_id, resolution]));
      const history = document.createElement('small');
      history.className = 'recovery-print-note';
      history.textContent = 'Print audit: ' + item.print_attempts.map((attempt) => {
        const resolution = resolutionByAttempt.get(attempt.attempt_id);
        const base = attempt.attempt_id.slice(0, 8) + ' · ' + attempt.status +
          ' · job ' + (attempt.job_id || 'unknown');
        if (!resolution) return base;
        return base + ' · operator ' + resolution.decision +
          ' · queue found ' + (resolution.queue_found ? 'yes' : 'no') +
          ' · ' + resolution.note;
      }).join(' | ');
      summary.append(history);
    }

    const details = document.createElement('small');
    const phase = item.phase || item.manifest?.phase || 'unknown phase';
    const updated = item.manifest?.updated_at ? new Date(item.manifest.updated_at).toLocaleString() : 'timestamp unavailable';
    const printDetail = latestPrint
      ? ` · queue ${latestPrint.queue_name || '?'} · document ${latestPrint.document_name || '?'} · job ${latestPrint.job_id || 'unknown'}`
      : item.print_lock_present ? ' · interrupted printer lock remains' : '';
    details.textContent = `${phase.replaceAll('_', ' ')} · ${completed}/${expected || '?'} photos · updated ${updated}${printDetail}`;

    const id = document.createElement('code');
    id.textContent = item.session_id || '';
    const actions = document.createElement('div');
    actions.className = 'recovery-card-actions';
    let updateResolutionControls = () => {};

    if (latestPrint && ['queued', 'submitting', 'uncertain'].includes(latestPrint.status) && !latestResolution) {
      actions.append(recoveryActionButton('Inspect Windows queue', 'recovery-secondary-button', async (event) => {
        const button = event.currentTarget;
        button.disabled = true;
        lastInspection = null;
        updateResolutionControls();
        try {
          const inspection = await InspectPrinterAttempt(item.session_id, latestPrint.attempt_id);
          lastInspection = inspection;
          updateResolutionControls();
          const observed = Array.isArray(inspection.jobs) && inspection.jobs.length
            ? inspection.jobs.map((job) => {
                const flags = Array.isArray(job.status) && job.status.length
                  ? job.status.join(', ')
                  : 'status unspecified';
                return `Job ${job.job_id}: ${flags}; pages ${job.pages_printed}/${job.total_pages || '?'}`;
              }).join(' · ')
            : 'No matching job is currently listed.';
          printNote.textContent = `${inspection.note} ${observed}`;
          printNote.className = 'recovery-print-note';
        } catch (error) {
          printNote.textContent = `Could not inspect the Windows queue: ${error}. Do not resubmit automatically.`;
          printNote.className = 'recovery-print-note';
        } finally {
          button.disabled = false;
        }
      }));
    }

    const hasStoredAttempt = Array.isArray(item.print_attempts) &&
      item.print_attempts.some((attempt) => attempt.attempt_id === latestPrint?.attempt_id);
    if (hasStoredAttempt && latestPrint && ['queued', 'submitting', 'uncertain'].includes(latestPrint.status) &&
        !latestResolution && !item.print_lock_present) {
      const resolvePrinterOutcome = async (decision, event) => {
        if (!lastInspection) {
          showToast('Inspect the Windows queue first. Resolution always performs another queue check before saving.');
          return;
        }
        if (decision !== 'unknown' && lastInspection.found) {
          showToast('The matching job is still listed. Wait until it leaves the queue, inspect the physical output, then inspect again.');
          return;
        }
        const confirmations = {
          printed: 'Confirm that you personally observed the physical print emerge. The matching job must no longer be listed in the Windows queue. This closes this attempt and permanently blocks retry.',
          not_printed: 'Confirm that you checked the printer/output tray and no paper emerged, and that the matching job is no longer listed in the Windows queue. Only this explicit decision permits a separate manual print attempt later.',
          unknown: 'Close this attempt with an unknown outcome? It will remain permanently blocked from retry. This does not mark it printed or not printed.',
        };
        if (!window.confirm(confirmations[decision])) return;
        const note = window.prompt('Enter a short operator note for the audit record (required, max 512 characters):');
        if (note === null) return;
        const button = event.currentTarget;
        button.disabled = true;
        try {
          await ResolvePrinterAttempt(item.session_id, latestPrint.attempt_id, decision, note);
          showToast('Operator print decision saved to the session manifest.');
          await refreshRecoveryItems();
        } catch (error) {
          showToast('Could not resolve this printer attempt: ' + error);
        } finally {
          button.disabled = false;
        }
      };
      const printedButton = recoveryActionButton('Confirm printed', 'recovery-secondary-button',
        (event) => resolvePrinterOutcome('printed', event));
      const notPrintedButton = recoveryActionButton('Confirm not printed', 'recovery-secondary-button',
        (event) => resolvePrinterOutcome('not_printed', event));
      const unknownButton = recoveryActionButton('Close as unknown · never retry', 'recovery-text-button',
        (event) => resolvePrinterOutcome('unknown', event));
      printedButton.disabled = true;
      notPrintedButton.disabled = true;
      unknownButton.disabled = true;
      actions.append(printedButton, notPrintedButton, unknownButton);
      // A fresh inspection result enables the decision controls. The backend
      // still performs its own exact queue inspection when a decision is saved.
      updateResolutionControls = () => {
        printedButton.disabled = !lastInspection || lastInspection.found;
        notPrintedButton.disabled = !lastInspection || lastInspection.found;
        unknownButton.disabled = !lastInspection;
      };
    }

    if (item.print_lock_present && item.print_lock_owner === 'orphaned' &&
        item.print_lock?.lease_version === 1) {
      actions.append(recoveryActionButton('Reconcile released printer lock', 'recovery-secondary-button', async (event) => {
        const button = event.currentTarget;
        if (!window.confirm(
          'Windows reports that the versioned kernel lease is no longer held. Reconciliation will exclusively claim the lock, ensure the manifest contains one uncertain print attempt, and remove the lock marker. It will NOT inspect or resubmit the print job. Continue?'
        )) return;
        button.disabled = true;
        try {
          const result = await ReconcileOrphanedPrinterLock(item.session_id);
          showToast('Printer lock reconciled. Attempt ' + result.attempt_id.slice(0, 8) +
            ' is ' + result.status + '. Inspect the Windows queue before resolving it.');
          await refreshRecoveryItems();
        } catch (error) {
          showToast('Could not reconcile the printer lock: ' + error);
          button.disabled = false;
        }
      }));
    }

    if (item.status === 'editing_pending' || item.status === 'timed_session_interrupted') {
      actions.append(recoveryActionButton(item.status === 'timed_session_interrupted' ? 'Recover saved photos' : 'Continue editing', 'recovery-primary-button', async (event) => {
        const button = event.currentTarget;
        button.disabled = true;
        try {
          const resumed = await ContinueRecoveredPhotoEditing(item.session_id);
          appState.recoveryItems = appState.recoveryItems.filter((entry) => entry.session_id !== item.session_id);
          renderRecoveryPanel();
          updatePhotoSession(resumed);
        } catch (error) {
          button.disabled = false;
          showToast('Could not restore this editing session. The original photos were left unchanged.');
        }
      }));
    }
    if (item.status === 'resume_available') {
      actions.append(recoveryActionButton('Continue session', 'recovery-primary-button', async (event) => {
        const button = event.currentTarget;
        button.disabled = true;
        try {
          const resumed = await ContinueRecoveredPhotoSession(item.session_id);
          appState.recoveryItems = appState.recoveryItems.filter((entry) => entry.session_id !== item.session_id);
          renderRecoveryPanel();
          updatePhotoSession(resumed);
        } catch (error) {
          button.disabled = false;
          showToast(`Could not continue this session: ${error}`);
        }
      }));
    }
    if (item.status === 'output_pending') {
      actions.append(recoveryActionButton('Retry local save', 'recovery-primary-button', async (event) => {
        const button = event.currentTarget;
        button.disabled = true;
        try {
          const recovered = await RetryRecoveredPhotoOutput(item.session_id);
          appState.recoveryItems = appState.recoveryItems.filter((entry) => entry.session_id !== item.session_id);
          renderRecoveryPanel();
          updatePhotoSession(recovered);
        } catch (error) {
          button.disabled = false;
          showToast(`Could not retry the preserved output: ${error}`);
          // A recovered output action crosses the camera lifecycle barrier.
          // Restore idle preview when the retry is refused before taking over
          // the player/result view; synthetic-only mode remains fail-closed.
          void ensureCameraPreview();
        }
      }));
    }
    actions.append(recoveryActionButton('Start a new session', 'recovery-secondary-button', async (event) => {
      if (!window.confirm('Start a new session with a new ID? The interrupted session and all its files will be kept unchanged.')) return;
      const button = event.currentTarget;
      button.disabled = true;
      try {
        const fresh = await RestartRecoveredPhotoSession(item.session_id);
        appState.recoveryItems = appState.recoveryItems.filter((entry) => entry.session_id !== item.session_id);
        renderRecoveryPanel();
        updatePhotoSession(fresh);
      } catch (error) {
        button.disabled = false;
        showToast(`Could not start a fresh session: ${error}`);
      }
    }));
    actions.append(recoveryActionButton('Inspect / export files', 'recovery-secondary-button', async (event) => {
      const button = event.currentTarget;
      button.disabled = true;
      try {
        await OpenPhotoSessionFolder(item.session_id);
      } catch (error) {
        showToast(`Could not open the session folder: ${error}`);
      } finally {
        button.disabled = false;
      }
    }));
    actions.append(recoveryActionButton('Hide for now', 'recovery-text-button', () => {
      appState.recoveryItems = appState.recoveryItems.filter((entry) => entry.session_id !== item.session_id);
      renderRecoveryPanel();
      showToast('Hidden for this launch. No session files were changed.');
    }));

    card.append(header, summary, details, id, actions);
    list.append(card);
  }
}

async function refreshRecoveryItems() {
  try {
    appState.recoveryItems = await ListInterruptedPhotoSessions();
    renderRecoveryPanel();
  } catch (error) {
    appState.recoveryItems = [];
    renderRecoveryPanel();
    byId('operator-summary').textContent = 'Could not check interrupted sessions. Refresh or ask the operator to inspect the error.';
    showToast(`Interrupted sessions could not be inspected safely: ${error}`);
  }
}

function renderExportablePhotos(items = appState.exportablePhotos) {
  const list = byId('export-list');
  list.replaceChildren();
  if (!items.length) {
    const empty = document.createElement('p');
    empty.className = 'recovery-panel-note';
    empty.textContent = 'No finalized local photos are available to export yet.';
    list.append(empty);
    return;
  }
  for (const item of items) {
    const card = document.createElement('article');
    card.className = 'recovery-card';
    const header = document.createElement('div');
    header.className = 'recovery-card-header';
    const title = document.createElement('strong');
    title.textContent = `Session ${String(item.session_id || '').slice(0, 8)}…`;
    const status = document.createElement('span');
    status.className = 'recovery-status recovery-status-resume_available';
    status.textContent = 'LOCAL JPEG';
    header.append(title, status);
    const summary = document.createElement('p');
    const savedAt = item.saved_at ? new Date(item.saved_at).toLocaleString() : 'Saved time unavailable';
    summary.textContent = `${formatRetentionBytes(Number(item.size_bytes) || 0)} · ${savedAt}`;
    const sessionID = document.createElement('code');
    sessionID.textContent = item.session_id || '';
    const actions = document.createElement('div');
    actions.className = 'recovery-card-actions';
    const button = recoveryActionButton('Export JPEG', 'secondary-button', () => exportSavedPhoto(item, button));
    actions.append(button);
    card.append(header, summary, sessionID, actions);
    list.append(card);
  }
}

async function refreshExportablePhotos() {
  try {
    appState.exportablePhotos = await ListExportablePhotos();
    renderExportablePhotos();
  } catch (error) {
    appState.exportablePhotos = [];
    renderExportablePhotos();
    showToast(`Saved photos could not be listed safely: ${error}`);
  }
}

async function exportSavedPhoto(item, button) {
  if (!item?.session_id || button.disabled) return;
  button.disabled = true;
  try {
    const destination = await ExportPhoto(item.session_id);
    if (destination) showToast('Finalized JPEG exported. The local saved photo was left unchanged.');
  } catch (error) {
    showToast(`JPEG export failed: ${error}`);
  } finally {
    button.disabled = false;
  }
}

function setSettingsWarning(message) {
  const warning = byId('settings-warning');
  warning.textContent = message || '';
  warning.classList.toggle('hidden', !message);
}

const stationSettingIDs = ['settings-shot-count', 'settings-countdown', 'settings-interval', 'settings-session-duration', 'settings-session-retention', 'settings-output-retention', 'settings-frame-path', 'module-payment-enabled', 'module-photo-session-enabled', 'module-output-editing-enabled', 'module-save-export-enabled'];
const stationSettingLabels = ['Photos per session', 'Countdown per photo', 'Delay between photos', 'Timed session duration', 'Keep completed sessions (days)', 'Keep finalized local photos (days)', 'Frame JSON file', 'Payment', 'Photo Session', 'Output Editing', 'Save / Export'];
let savedStationForm = '';
let lockedStationDraft = null;
let stationDraftConflict = false;
let lockedNetworkDraft = null;
let savedNetworkForm = '';
let lockedMaintenanceDraft = null;
let savedMaintenanceForm = '';
function networkFormValue() {
  return JSON.stringify({ key: byId('lan-delivery-interface').value, expiry: byId('lan-link-expiry').value,
    limit: byId('lan-download-limit').value, risk: byId('lan-delivery-http-risk').checked });
}
function maintenanceFormValue() {
  return JSON.stringify({ adapter: byId('smb-admin-interface').value, local: byId('smb-admin-local-address').value,
    remote: byId('smb-admin-remote-addresses').value });
}
function stationFormValue() {
  return JSON.stringify(stationSettingIDs.map((id) => {
    const node = byId(id);
    return node.type === 'checkbox' ? node.checked : node.value;
  }));
}
function updateStationDirty() {
  const dirty = stationDraftConflict || (Boolean(savedStationForm) && stationFormValue() !== savedStationForm);
  byId('settings-save-status').textContent = dirty ? 'Unsaved station settings' : 'No unsaved station settings';
  return dirty;
}
function confirmDiscardStationSettings() {
  const networkDirty = Boolean(lockedNetworkDraft || (savedNetworkForm && savedNetworkForm !== networkFormValue()) ||
    lockedMaintenanceDraft || (savedMaintenanceForm && savedMaintenanceForm !== maintenanceFormValue()));
  return !(updateStationDirty() || networkDirty) || window.confirm('Discard unsaved station or network settings? Other sections have their own actions.');
}

function setStationFormValues(values) {
  stationSettingIDs.forEach((id, index) => {
    const node = byId(id);
    if (node.type === 'checkbox') {
      node.checked = values[index];
      node.nextElementSibling.textContent = node.checked ? 'ON' : 'OFF';
    } else node.value = values[index];
  });
  const templates = byId('settings-frame-template');
  templates.value = [...templates.options].some((item) => item.value === byId('settings-frame-path').value)
    ? byId('settings-frame-path').value : '';
  updateStationDirty();
}

function restoreLockedStationDraft() {
  if (!lockedStationDraft) return;
  const result = inspectDraft(lockedStationDraft, JSON.parse(stationFormValue()));
  if (result.conflicts.length) {
    stationDraftConflict = true;
    const current = JSON.parse(stationFormValue());
    const list = byId('station-draft-conflict-values');
    list.replaceChildren();
    const display = (value) => typeof value === 'boolean' ? (value ? 'ON' : 'OFF') : (value || '(empty)');
    for (const change of result.conflicts) {
      const item = document.createElement('li');
      item.textContent = `${stationSettingLabels[change.index]}: current ${display(current[change.index])}; previous edit ${display(change.value)}.`;
      list.append(item);
    }
    byId('settings-capture').inert = true;
    document.querySelector('.module-settings').inert = true;
    byId('station-draft-conflict').classList.remove('hidden');
    updateStationDirty();
    return;
  }
  setStationFormValues(result.merged);
  lockedStationDraft = null;
  showToast('Unsaved station settings restored. Review and save them when ready.');
}

function populateSettingsForm(settings) {
  appState.settings = settings;
  byId('settings-shot-count').value = String(settings.shot_count || 3);
  byId('settings-countdown').value = settings.countdown || '3s';
  byId('settings-interval').value = settings.interval || '1s';
  byId('settings-session-duration').value = settings.session_duration || '1m';
  byId('settings-session-retention').value = String(settings.session_retention_days || 0);
  byId('settings-output-retention').value = String(settings.output_retention_days || 0);
  byId('settings-frame-path').value = settings.frame_path || '';
  const modules = settings.modules || {};
  byId('module-payment-enabled').checked = Boolean(modules.payment?.enabled);
  byId('module-photo-session-enabled').checked = modules.photo_session?.enabled !== false;
  byId('module-output-editing-enabled').checked = modules.output_editing?.enabled !== false;
  byId('module-save-export-enabled').checked = modules.save_export?.enabled !== false;
  for (const id of ['module-payment-enabled', 'module-photo-session-enabled', 'module-output-editing-enabled', 'module-save-export-enabled']) {
    const input = byId(id);
    input.nextElementSibling.textContent = input.checked ? 'ON' : 'OFF';
  }
  const templateSelect = byId('settings-frame-template');
  templateSelect.replaceChildren(new Option('Choose a built-in frame template?', ''));
  for (const template of settings.frame_templates || []) {
    templateSelect.add(new Option(template.name + ' ? ' + template.slot_count + ' photos', template.path));
  }
  templateSelect.value = (settings.frame_templates || []).some((item) => item.path === settings.frame_path)
    ? settings.frame_path : '';
  byId('settings-config-path').textContent = settings.config_path || 'Local station config';
  setSettingsWarning(settings.load_warning || '');
  const homeWarning = byId('home-settings-warning');
  homeWarning.textContent = settings.load_warning
    ? 'Station settings need attention. Open Settings & frame to review and save a valid profile.'
    : '';
  homeWarning.classList.toggle('hidden', !settings.load_warning);
  savedStationForm = stationFormValue();
  updateStationDirty();
}

function setSmbAdminWarning(message) {
  const warning = byId('smb-admin-warning');
  warning.textContent = message || '';
  warning.classList.toggle('hidden', !message);
}

function setSmbAdminBusy(busy) {
  appState.smbAdminBusy = busy;
  for (const id of ['refresh-smb-admin', 'enable-smb-admin', 'disable-smb-admin', 'smb-admin-interface', 'smb-admin-local-address', 'smb-admin-remote-addresses']) {
    const node = byId(id);
    if (node) node.disabled = busy;
  }
}

function populateSmbAdminLocalAddresses() {
  const interfaceAlias = byId('smb-admin-interface').value;
  const selected = appState.smbAdminInterfaces.find((item) => item.interface_alias === interfaceAlias);
  const localSelect = byId('smb-admin-local-address');
  const previous = localSelect.value;
  localSelect.replaceChildren();
  if (!selected || !Array.isArray(selected.local_addresses) || selected.local_addresses.length === 0) {
    const option = document.createElement('option');
    option.value = '';
    option.textContent = 'No IPv4 address found';
    localSelect.append(option);
    return;
  }
  for (const address of selected.local_addresses) {
    const option = document.createElement('option');
    option.value = address;
    option.textContent = address;
    localSelect.append(option);
  }
  const preferred = appState.smbAdminStatus?.allow_local_addresses?.[0];
  if (selected.local_addresses.includes(previous)) localSelect.value = previous;
  else if (preferred && selected.local_addresses.includes(preferred)) localSelect.value = preferred;
  else localSelect.selectedIndex = 0;
}

function populateSmbAdminInterfaces(items) {
  appState.smbAdminInterfaces = Array.isArray(items) ? items : [];
  const select = byId('smb-admin-interface');
  const previous = select.value;
  select.replaceChildren();
  for (const item of appState.smbAdminInterfaces) {
    const option = document.createElement('option');
    option.value = item.interface_alias;
    const addresses = Array.isArray(item.local_addresses) ? item.local_addresses.join(', ') : '';
    option.textContent = `${item.interface_alias} — ${addresses} (${item.network_profile})`;
    select.append(option);
  }
  if (appState.smbAdminInterfaces.length === 0) {
    const option = document.createElement('option');
    option.value = '';
    option.textContent = 'No active physical adapter with IPv4 found';
    select.append(option);
  } else if (appState.smbAdminInterfaces.some((item) => item.interface_alias === previous)) {
    select.value = previous;
  } else {
    const allowedLocal = appState.smbAdminStatus?.allow_local_addresses?.[0];
    const allowedInterface = appState.smbAdminInterfaces.find((item) =>
      Array.isArray(item.local_addresses) && item.local_addresses.includes(allowedLocal)
    );
    if (allowedInterface) select.value = allowedInterface.interface_alias;
  }
  populateSmbAdminLocalAddresses();
}

function renderSmbAdminStatus(status) {
  appState.smbAdminStatus = status;
  const lines = [
    `LanmanServer: ${status.service_state} / ${status.service_start_mode}`,
    `AutoShareWks: ${status.auto_share_wks_configured ? status.auto_share_wks : 'not explicitly configured'}`,
    `PhotoBooth TCP 445 Block: ${status.smb_block_rule_active ? 'active' : 'not verified'}`,
    `NetBIOS TCP Block: ${status.netbios_tcp_block_rule_active ? 'active' : 'not verified'}`,
    `NetBIOS UDP Block: ${status.netbios_udp_block_rule_active ? 'active' : 'not verified'}`,
  ];
  if (status.allow_rule_present) {
    lines.push(`Remote allowlist: ${(status.allowed_remote_addresses || []).join(', ') || 'present; source list unavailable'}`);
    lines.push(`Allowed local address: ${(status.allow_local_addresses || []).join(', ') || 'unknown'}`);
  } else {
    lines.push('PhotoBooth remote Allow rule: absent');
  }
  const disabled = status.service_state === 'Stopped' &&
    status.service_start_mode === 'Disabled' &&
    status.auto_share_wks === 0 &&
    !status.allow_rule_present &&
    status.smb_block_rule_active &&
    status.netbios_tcp_block_rule_active &&
    status.netbios_udp_block_rule_active;
  const enabled = status.service_state === 'Running' &&
    status.service_start_mode === 'Auto' &&
    status.auto_share_wks === 1 &&
    status.allow_rule_present &&
    status.smb_block_rule_active &&
    status.netbios_tcp_block_rule_active &&
    status.netbios_udp_block_rule_active;
  byId('smb-admin-policy').textContent = disabled ? 'DEFAULT OFF - STATE MATCH' : enabled ? 'OPT-IN - STATE MATCH' : 'REVIEW REQUIRED';
  byId('smb-admin-status').textContent = lines.join(' | ');
}

function setLANDeliveryWarning(message) {
  const node = byId('lan-delivery-warning');
  node.textContent = message || '';
  node.classList.toggle('hidden', !message);
}

function lanInterfaceKey(item) {
  return JSON.stringify([item.index, item.name, item.address, item.client_subnet]);
}

function selectedLANInterface() {
  return appState.lanInterfaces.find((item) => lanInterfaceKey(item) === byId('lan-delivery-interface').value);
}

function renderLANDeliverySelection() {
  const selected = selectedLANInterface();
  const busy = appState.lanSaving || byId('refresh-lan-delivery').disabled;
  const listener = appState.lanListenerStatus;
  const canStop = listener?.running || listener?.cleanup_required;
	const expiry = byId('lan-link-expiry');
	const limit = byId('lan-download-limit');
	const validPolicy = expiry.validity.valid && expiry.value !== '' && limit.validity.valid && limit.value !== '';
	expiry.disabled = busy || Boolean(canStop);
	limit.disabled = busy || Boolean(canStop);
  byId('lan-delivery-address').value = selected?.address || '';
  byId('lan-delivery-subnet').textContent = selected ? 'Trusted client subnet candidate: ' + selected.client_subnet : 'Select an interface to inspect its subnet.';
  byId('lan-delivery-interface').disabled = busy || Boolean(canStop);
  byId('lan-delivery-http-risk').disabled = busy || Boolean(canStop) || !selected;
  byId('save-lan-delivery').disabled = busy || Boolean(canStop) || !selected || !byId('lan-delivery-http-risk').checked || !validPolicy;
  const toggle = byId('toggle-lan-listener');
  toggle.disabled = busy || !listener || (!canStop && (!selected || lanInterfaceKey(selected) !== appState.lanSavedKey || !byId('lan-delivery-http-risk').checked || !validPolicy || Number(expiry.value) !== appState.lanSavedExpiry || Number(limit.value) !== appState.lanSavedLimit));
  toggle.textContent = canStop ? 'Stop LAN listener' : 'Start LAN listener';
  byId('lan-delivery-policy').textContent = listener?.running ? 'LISTENER ON' : (listener?.cleanup_required ? 'CLEANUP REQUIRED' : 'LOCAL ONLY');
}

async function refreshLANDelivery() {
  setLANDeliveryWarning('');
  byId('lan-delivery-status').textContent = 'Discovering active private IPv4 interfaces…';
  byId('refresh-lan-delivery').disabled = true;
  renderLANDeliverySelection();
  try {
    const [network, listenerStatus] = await Promise.allSettled([
      Promise.all([ListLANInterfaces(), GetLANDeliverySelection()]),
      GetLANListenerStatus(),
    ]);
    if (listenerStatus.status === 'fulfilled') appState.lanListenerStatus = listenerStatus.value;
    if (network.status === 'rejected') throw network.reason;
    if (listenerStatus.status === 'rejected') throw listenerStatus.reason;
    const [interfaces, saved] = network.value;
    const listener = appState.lanListenerStatus;
    appState.lanInterfaces = Array.isArray(interfaces) ? interfaces : [];
    const select = byId('lan-delivery-interface');
    const savedKey = saved?.interface_index ? lanInterfaceKey({ ...saved, index: saved.interface_index, name: saved.interface_name }) : '';
    appState.lanSavedKey = savedKey;
    const placeholder = document.createElement('option');
    placeholder.value = '';
    placeholder.textContent = appState.lanInterfaces.length ? 'Select an interface' : 'No eligible private IPv4 interface found';
    select.replaceChildren(placeholder);
    for (const item of appState.lanInterfaces) {
      const option = document.createElement('option');
      option.value = lanInterfaceKey(item);
      option.textContent = item.name + ' — ' + item.address + ' (' + item.client_subnet + ')';
      select.append(option);
    }
    select.value = appState.lanInterfaces.some((item) => lanInterfaceKey(item) === savedKey) ? savedKey : '';
    byId('lan-delivery-http-risk').checked = Boolean(select.value && saved?.http_risk_accepted);
    byId('lan-link-expiry').value = String(saved?.link_expiry_minutes || 15);
    byId('lan-download-limit').value = String(saved?.download_limit || 3);
    appState.lanSavedExpiry = Number(byId('lan-link-expiry').value);
    appState.lanSavedLimit = Number(byId('lan-download-limit').value);
    savedNetworkForm = networkFormValue();
    if (listener.cleanup_required) {
      byId('lan-delivery-status').textContent = 'The listener is stopped. Retry Stop LAN listener to finish firewall cleanup.';
    } else if (listener.running) {
      byId('lan-delivery-status').textContent = 'LAN listener is running for this app session.';
    } else if (!appState.lanInterfaces.length) {
      byId('lan-delivery-status').textContent = 'No active private IPv4 address was found. Connect the booth to its intended customer network and refresh.';
    } else if (savedKey && !select.value) {
      byId('lan-delivery-status').textContent = 'The saved network has changed or is unavailable. Select the current guest network and review the HTTP risk again.';
    } else {
      byId('lan-delivery-status').textContent = appState.lanInterfaces.length + ' eligible address(es) found. LAN delivery is disabled.';
    }
  } catch (error) {
    appState.lanInterfaces = [];
    byId('lan-delivery-interface').value = '';
    byId('lan-delivery-http-risk').checked = false;
    byId('lan-delivery-status').textContent = 'Could not inspect LAN interfaces or saved selection.';
    setLANDeliveryWarning(String(error));
  } finally {
    byId('refresh-lan-delivery').disabled = false;
    renderLANDeliverySelection();
  }
}

async function saveLANDelivery() {
  const selected = selectedLANInterface();
  if (!selected || byId('save-lan-delivery').disabled) return;
  appState.lanSaving = true;
  byId('refresh-lan-delivery').disabled = true;
  renderLANDeliverySelection();
  setLANDeliveryWarning('');
  try {
    const saved = await SaveLANDeliverySelection({
      interface_index: selected.index,
      interface_name: selected.name,
      address: selected.address,
      client_subnet: selected.client_subnet,
      http_risk_accepted: true,
      link_expiry_minutes: Number(byId('lan-link-expiry').value),
      download_limit: Number(byId('lan-download-limit').value),
      mode: 'local',
    });
    appState.lanSavedKey = lanInterfaceKey({ ...saved, index: saved.interface_index, name: saved.interface_name });
    appState.lanSavedExpiry = saved.link_expiry_minutes;
    appState.lanSavedLimit = saved.download_limit;
    savedNetworkForm = networkFormValue();
    byId('lan-delivery-status').textContent = 'Saved ' + saved.interface_name + ' / ' + saved.address + ' for trusted subnet ' + saved.client_subnet + '. LAN delivery is still disabled.';
    showToast('LAN network selection saved. Delivery remains local-only.');
  } catch (error) {
    setLANDeliveryWarning(String(error));
  } finally {
    appState.lanSaving = false;
    byId('refresh-lan-delivery').disabled = false;
    renderLANDeliverySelection();
  }
}

async function toggleLANListener() {
  if (byId('toggle-lan-listener').disabled) return;
  const listener = appState.lanListenerStatus;
  appState.lanSaving = true;
  byId('refresh-lan-delivery').disabled = true;
  renderLANDeliverySelection();
  let failure;
  try {
    await SetLANListenerEnabled(!(listener.running || listener.cleanup_required));
  } catch (error) {
    failure = String(error);
  } finally {
    appState.lanSaving = false;
    await refreshLANDelivery();
    if (failure) setLANDeliveryWarning(failure);
  }
}
async function refreshSmbAdminState() {
  setSmbAdminWarning('');
  setSmbAdminBusy(true);
  byId('smb-admin-status').textContent = 'Reading Windows SMB service, registry and firewall state…';
  try {
    const [status, interfaces] = await Promise.all([GetSmbAdminStatus(), GetSmbAdminInterfaces()]);
    renderSmbAdminStatus(status);
    populateSmbAdminInterfaces(interfaces);
    savedMaintenanceForm = maintenanceFormValue();
  } catch (error) {
    appState.smbAdminStatus = null;
    byId('smb-admin-policy').textContent = 'STATUS UNAVAILABLE';
    byId('smb-admin-status').textContent = 'Could not verify the Windows SMB service/firewall state.';
    setSmbAdminWarning(String(error));
  } finally {
    setSmbAdminBusy(false);
  }
}

async function enableSmbRemoteAdmin() {
  if (appState.smbAdminBusy) return;
  const interfaceAlias = byId('smb-admin-interface').value;
  const selected = appState.smbAdminInterfaces.find((item) => item.interface_alias === interfaceAlias);
  const localAddress = byId('smb-admin-local-address').value;
  const remoteAddresses = byId('smb-admin-remote-addresses').value.trim();
  if (!selected || selected.network_profile !== 'Private') {
    setSmbAdminWarning('Change the selected trusted Windows network to Private in Windows Settings first. PhotoBooth never changes a Public profile automatically.');
    return;
  }
  if (!localAddress || !remoteAddresses) {
    setSmbAdminWarning('Select a booth IPv4 address and enter at least one trusted maintenance-device IPv4 address.');
    return;
  }
  const confirmed = window.confirm(
    `Enable Windows SMB remote administration on ${interfaceAlias} (${localAddress})?\n\nTCP 445 will be allowed only from these explicit source addresses:\n${remoteAddresses}\n\nThis is a machine-wide change and Windows will request Administrator approval.`
  );
  if (!confirmed) return;
  setSmbAdminBusy(true);
  setSmbAdminWarning('');
  try {
    await SetSmbAdminEnabled(true, interfaceAlias, localAddress, remoteAddresses);
    showToast('Windows SMB remote administration enabled for the selected allowlist.');
  } catch (error) {
    setSmbAdminWarning(String(error));
  } finally {
    await refreshSmbAdminState();
  }
}

async function disableSmbRemoteAdmin() {
  if (appState.smbAdminBusy) return;
  const confirmed = window.confirm(
    'Disable Windows SMB remote administration?\n\nPhotoBooth will block inbound SMB/NetBIOS, remove only its own Allow rule, set AutoShareWks=0 and stop/disable LanmanServer. Existing custom shares are not deleted. Windows will request Administrator approval.'
  );
  if (!confirmed) return;
  setSmbAdminBusy(true);
  setSmbAdminWarning('');
  try {
    await SetSmbAdminEnabled(false, '', '', '');
    showToast('Windows SMB remote administration disabled.');
  } catch (error) {
    setSmbAdminWarning(String(error));
  } finally {
    await refreshSmbAdminState();
  }
}


function setOperatorAuthError(message) {
  const error = byId('operator-auth-error');
  error.textContent = message || '';
  error.classList.toggle('hidden', !message);
}

function renderOperatorPIN() {
  const length = appState.operatorPin.length;
  byId('operator-pin-dots').textContent = Array.from({ length: 8 }, (_, index) =>
    index < length ? '●' : '○'
  ).join('  ');
  const submit = byId('operator-auth-submit');
  submit.disabled = length !== 8 || appState.operatorBusy;
  submit.textContent = appState.operatorSetupMode ? 'Create PIN' : 'Unlock settings';
}

function handleOperatorEntryGesture() {
  if (appState.operatorMode || !byId('operator-auth-overlay').classList.contains('hidden')) return;
  appState.operatorEntryTapCount += 1;
  if (appState.operatorEntryTapTimer) clearTimeout(appState.operatorEntryTapTimer);
  if (appState.operatorEntryTapCount >= 5) {
    appState.operatorEntryTapCount = 0;
    appState.operatorEntryTapTimer = null;
    void beginOperatorLogin();
    return;
  }
  appState.operatorEntryTapTimer = setTimeout(() => {
    appState.operatorEntryTapCount = 0;
    appState.operatorEntryTapTimer = null;
  }, 2500);
}

async function beginOperatorLogin() {
  try {
    appState.operatorPin = '';
    appState.operatorPinFirst = '';
    appState.operatorSetupMode = await OperatorSetupRequired();
    setOperatorAuthError('');
    byId('operator-auth-title').textContent = appState.operatorSetupMode ? 'Create operator PIN' : 'Operator access';
    byId('operator-auth-message').textContent = appState.operatorSetupMode
      ? 'Create an 8-digit PIN for this booth. You will enter it twice to confirm.'
      : 'Enter the 8-digit station PIN to open settings.';
    byId('operator-keypad').classList.remove('hidden');
    byId('operator-auth-submit').classList.remove('hidden');
    byId('operator-pin-dots').classList.remove('hidden');
    byId('operator-auth-overlay').classList.remove('hidden');
    renderOperatorPIN();
    byId('operator-auth-cancel').focus();
  } catch (error) {
    showToast('Operator access is unavailable: ' + error);
  }
}

function closeOperatorLogin() {
  appState.operatorPin = '';
  appState.operatorPinFirst = '';
  appState.operatorSetupMode = false;
  appState.operatorBusy = false;
  byId('operator-auth-overlay').classList.add('hidden');
  setOperatorAuthError('');
  renderOperatorPIN();
  if (!appState.operatorMode) byId('start-session').focus();
}

function addOperatorPINDigit(digit) {
  if (appState.operatorBusy || appState.operatorPin.length >= 8 || !/^[0-9]$/.test(digit)) return;
  appState.operatorPin += digit;
  setOperatorAuthError('');
  renderOperatorPIN();
  if (appState.operatorPin.length !== 8) return;

  if (appState.operatorSetupMode && !appState.operatorPinFirst) {
    appState.operatorPinFirst = appState.operatorPin;
    appState.operatorPin = '';
    byId('operator-auth-message').textContent = 'Enter the same 8-digit PIN again to confirm.';
    renderOperatorPIN();
    return;
  }
  if (appState.operatorSetupMode && appState.operatorPin !== appState.operatorPinFirst) {
    appState.operatorPin = '';
    setOperatorAuthError('The PINs do not match. Please enter the confirmation again.');
    renderOperatorPIN();
    return;
  }
  void submitOperatorLogin();
}

async function submitOperatorLogin() {
  if (appState.operatorBusy || appState.operatorPin.length !== 8) return;
  appState.operatorBusy = true;
  renderOperatorPIN();
  setOperatorAuthError('');
  try {
    if (appState.operatorSetupMode) {
      await SetupOperatorPIN(appState.operatorPinFirst);
    } else {
      await AuthenticateOperator(appState.operatorPin);
    }
    appState.operatorPin = '';
    appState.operatorPinFirst = '';
    appState.operatorMode = true;
    updateKioskMode(appState.kioskMode);
    closeOperatorLogin();
    await openSettings();
  } catch (error) {
    appState.operatorPin = '';
    if (appState.operatorSetupMode) {
      try {
        const stillNeedsSetup = await OperatorSetupRequired();
        if (!stillNeedsSetup) {
          appState.operatorSetupMode = false;
          appState.operatorPinFirst = '';
          byId('operator-auth-title').textContent = 'Operator access';
          byId('operator-auth-message').textContent = 'Enter the 8-digit station PIN to open settings.';
          setOperatorAuthError('The station PIN is already configured. Enter it to continue.');
        } else {
          setOperatorAuthError('Could not create the station PIN. Please try again.');
        }
      } catch {
        setOperatorAuthError('Operator setup is unavailable. Please restart PhotoBooth.');
      }
    } else {
      setOperatorAuthError('Operator authentication failed. Check the PIN or wait before trying again.');
    }
    renderOperatorPIN();
  } finally {
    appState.operatorBusy = false;
    renderOperatorPIN();
  }
}

async function changeOperatorPIN() {
  if (updateStationDirty()) { showToast('Save or discard station settings before changing the PIN.'); return; }
  const currentPIN = byId('operator-current-pin').value;
  const newPIN = byId('operator-new-pin').value;
  const confirmPIN = byId('operator-confirm-pin').value;
  const warning = byId('operator-pin-change-warning');
  const showWarning = (message) => {
    warning.textContent = message || '';
    warning.classList.toggle('hidden', !message);
  };
  if (!/^[0-9]{8}$/.test(currentPIN) || !/^[0-9]{8}$/.test(newPIN)) {
    showWarning('All PIN entries must contain exactly 8 digits.');
    return;
  }
  if (newPIN !== confirmPIN) {
    showWarning('The new PIN entries do not match.');
    return;
  }
  byId('change-operator-pin').disabled = true;
  showWarning('');
  try {
    await ChangeOperatorPIN(currentPIN, newPIN);
    byId('operator-current-pin').value = '';
    byId('operator-new-pin').value = '';
    byId('operator-confirm-pin').value = '';
    showToast('Operator PIN changed. PhotoBooth returned to Customer Mode.');
  } catch (error) {
    showWarning('The PIN could not be changed. Check the current PIN and try again.');
  } finally {
    byId('change-operator-pin').disabled = false;
  }
}

async function exitPhotoBooth() {
  if (!confirmDiscardStationSettings()) return;
  if (!window.confirm('Exit PhotoBooth and return to the operating-system desktop?')) return;
  try { await ExitPhotoBooth(); }
  catch (error) { showToast('Could not exit PhotoBooth: ' + error); }
}

async function notifyOperatorActivity() {
  if (!appState.operatorMode) return;
  const now = Date.now();
  if (now - appState.lastOperatorTouchAt < 20000) return;
  appState.lastOperatorTouchAt = now;
  try {
    await TouchOperatorActivity();
  } catch {
    // The backend's lock event will return the UI to Customer Mode.
  }
}

function clearOperatorViewState() {
  appState.recoveryItems = [];
  appState.settings = null;
  appState.smbAdminInterfaces = [];
  appState.smbAdminStatus = null;
  appState.framePackageCandidate = null;
  appState.framePackageState = null;
  appState.retentionPreview = null;
  byId('recovery-list').replaceChildren();
  byId('recovery-panel').classList.add('hidden');
  byId('frame-package-list').replaceChildren();
  byId('frame-package-candidate').replaceChildren();
  byId('retention-preview').classList.add('hidden');
  byId('settings-warning').textContent = '';
  byId('operator-pin-change-warning').textContent = '';
  byId('settings-shot-count').value = '';
  byId('settings-countdown').value = '';
  byId('settings-interval').value = '';
  byId('settings-session-duration').value = '';
  savedStationForm = '';
  byId('settings-session-retention').value = '';
  byId('settings-output-retention').value = '';
  byId('lan-delivery-interface').replaceChildren();
  byId('lan-delivery-address').value = '';
  byId('lan-delivery-http-risk').checked = false;
  byId('lan-link-expiry').value = '';
  byId('lan-download-limit').value = '';
  savedNetworkForm = '';
  savedMaintenanceForm = '';
  for (const id of ['settings-frame-path', 'settings-config-path', 'smb-admin-remote-addresses',
    'smb-admin-status', 'smb-admin-interface', 'smb-admin-local-address', 'active-frame-path',
    'frame-package-path', 'operator-current-pin', 'operator-new-pin', 'operator-confirm-pin']) {
    const node = byId(id);
    if (node) {
      if ('value' in node) node.value = '';
      else node.textContent = '';
    }
  }
}

function handleOperatorModeLocked() {
  if (appState.operatorMode && appState.currentView === 'settings' && savedStationForm && !stationDraftConflict) {
    lockedStationDraft = captureDraft(JSON.parse(savedStationForm), JSON.parse(stationFormValue())) || lockedStationDraft;
  }
  if (appState.operatorMode && appState.currentView === 'settings' && savedNetworkForm && savedNetworkForm !== networkFormValue()) {
    const { key, expiry, limit } = JSON.parse(networkFormValue());
    lockedNetworkDraft = { key, expiry, limit };
  }
  if (appState.operatorMode && appState.currentView === 'settings' && savedMaintenanceForm && savedMaintenanceForm !== maintenanceFormValue()) {
    lockedMaintenanceDraft = JSON.parse(maintenanceFormValue());
  }
  clearOperatorViewState();
  stationDraftConflict = false;
  byId('settings-capture').inert = false;
  document.querySelector('.module-settings').inert = false;
  byId('station-draft-conflict').classList.add('hidden');
  byId('network-draft-notice').classList.add('hidden');
  byId('maintenance-draft-notice').classList.add('hidden');
  appState.operatorMode = false;
  updateKioskMode(appState.kioskMode);
  appState.operatorPin = '';
  appState.operatorBusy = false;
  byId('operator-auth-overlay').classList.add('hidden');
  if (appState.currentView === 'settings') {
    showView('idle');
    void ensureCameraPreview();
  }
}

async function openSettings() {
  try {
    await StopCameraPreview();
    try { await DiscardRetentionPreview(); } catch {}
    appState.retentionPreview = null;
    byId('retention-preview').classList.add('hidden');
    setRetentionWarning('');
    const settings = await GetPlayerSettings();
    populateSettingsForm(settings);
    restoreLockedStationDraft();
    await refreshFramePackageState();
    await refreshRecoveryItems();
    await refreshExportablePhotos();
    await refreshLANDelivery();
    byId('network-draft-notice').classList.toggle('hidden', !lockedNetworkDraft);
    showView('settings');
    if (appState.bridge?.os === 'windows') {
      await refreshSmbAdminState();
      byId('maintenance-draft-notice').classList.toggle('hidden', !lockedMaintenanceDraft);
    } else {
      byId('smb-admin-policy').textContent = 'WINDOWS ONLY';
      byId('smb-admin-status').textContent = 'Windows SMB administration is unavailable on this operating system.';
      for (const id of ['refresh-smb-admin', 'enable-smb-admin', 'disable-smb-admin', 'smb-admin-interface', 'smb-admin-local-address', 'smb-admin-remote-addresses']) {
        byId(id).disabled = true;
      }
    }
  } catch (error) {
    showToast(`Could not load station settings: ${error}`);
    void ensureCameraPreview();
  }
}

async function browseFrameConfig() {
  try {
    const path = await BrowseFrameConfig();
    if (path) { byId('settings-frame-path').value = path; updateStationDirty(); }
  } catch (error) {
    setSettingsWarning(`Could not open the frame picker: ${error}`);
  }
}

async function saveSettings() {
  const button = byId('save-settings');
  if (stationDraftConflict) {
    setSettingsWarning('Choose whether to apply or discard the previous unsaved edits before saving.');
    byId('station-draft-conflict').scrollIntoView({ block: 'center' });
    return;
  }
  if (!byId('settings-session-duration').value.trim()) {
    setSettingsWarning('Enter a timed session duration, for example 60s or 2m.');
    byId('settings-session-duration').focus();
    return;
  }
  button.disabled = true;
  setSettingsWarning('');
  try {
    const saved = await SavePlayerSettings({
      shot_count: Number(byId('settings-shot-count').value),
      countdown: byId('settings-countdown').value.trim(),
      interval: byId('settings-interval').value.trim(),
      session_duration: byId('settings-session-duration').value.trim(),
      session_retention_days: Number(byId('settings-session-retention').value),
      output_retention_days: Number(byId('settings-output-retention').value),
      frame_path: byId('settings-frame-path').value.trim(),
      modules: {
        payment: { enabled: byId('module-payment-enabled').checked },
        photo_session: { enabled: byId('module-photo-session-enabled').checked },
        output_editing: { enabled: byId('module-output-editing-enabled').checked },
        save_export: { enabled: byId('module-save-export-enabled').checked },
      },
    });
    populateSettingsForm(saved);
    await refreshCustomerReady();
    appState.retentionPreview = null;
    byId('retention-preview').classList.add('hidden');
    setRetentionWarning('');
    appState.session = await CurrentPhotoSession();
    // Keep the operator in Settings; updatePhotoSession also routes to the
    // guest/home view when the session is idle.
    await refreshFramePackageState();
    showToast('Station settings saved locally.');
  } catch (error) {
    const message = String(error);
    if (message.includes('capture.session_duration')) {
      setSettingsWarning('Enter a positive timed session duration, for example 60s or 2m.');
      byId('settings-session-duration').focus();
    } else setSettingsWarning(message);
  } finally {
    button.disabled = false;
  }
}

async function cancelSettings() {
  if (!confirmDiscardStationSettings()) return;
  lockedStationDraft = null;
  stationDraftConflict = false;
  byId('settings-capture').inert = false;
  document.querySelector('.module-settings').inert = false;
  lockedNetworkDraft = null;
  lockedMaintenanceDraft = null;
  byId('network-draft-notice').classList.add('hidden');
  byId('maintenance-draft-notice').classList.add('hidden');
  byId('station-draft-conflict').classList.add('hidden');
  try { await DiscardRetentionPreview(); } catch {}
  appState.retentionPreview = null;
  byId('retention-preview').classList.add('hidden');
  appState.operatorMode = false;
  updateKioskMode(appState.kioskMode);
  await LockOperatorMode();
  clearOperatorViewState();
  showView('idle');
  void ensureCameraPreview();
}

function setRetentionWarning(message) {
  const warning = byId('retention-warning');
  warning.textContent = message || '';
  warning.classList.toggle('hidden', !message);
}

function setRetentionBusy(busy) {
  appState.retentionBusy = busy;
  byId('preview-retention').disabled = busy;
  byId('apply-retention').disabled = busy || !appState.retentionPreview ||
    appState.retentionPreview.disabled || appState.retentionPreview.truncated || appState.retentionPreview.candidate_count < 1;
  byId('cancel-retention').disabled = busy;
  byId('settings-session-retention').disabled = busy;
  byId('settings-output-retention').disabled = busy;
  byId('save-settings').disabled = busy;
  byId('cancel-settings').disabled = busy;
}

function formatRetentionBytes(bytes) {
  const value = Number(bytes || 0);
  if (value < 1024) return `${value} B`;
  const units = ['KB', 'MB', 'GB', 'TB'];
  let scaled = value;
  let unit = -1;
  do {
    scaled /= 1024;
    unit++;
  } while (scaled >= 1024 && unit < units.length - 1);
  return `${scaled.toFixed(2)} ${units[unit]}`;
}

function renderRetentionPreview(preview) {
  appState.retentionPreview = preview;
  const panel = byId('retention-preview');
  const summary = byId('retention-summary');
  const candidates = byId('retention-candidates');
  summary.replaceChildren();
  candidates.replaceChildren();
  panel.classList.remove('hidden');

  const headline = document.createElement('strong');
  if (preview.disabled) {
    headline.textContent = 'Retention is disabled. Nothing can be deleted with the current 0-day policies.';
  } else if (preview.candidate_count === 0) {
    headline.textContent = 'No expired PhotoBooth data matched the enabled policies.';
  } else {
    headline.textContent = `${preview.candidate_count} candidate folders · ${preview.total_files} files · ${formatRetentionBytes(preview.total_bytes)}`;
  }
  const metadata = document.createElement('p');
  metadata.textContent = `Scanned ${preview.scanned_count} recognized folders · skipped ${preview.skipped_count} unsafe or incomplete entries · preview created ${new Date(preview.generated_at).toLocaleString()}`;
  summary.append(headline, metadata);

  for (const item of (preview.candidates || [])) {
    const row = document.createElement('article');
    row.className = 'retention-candidate';
    const title = document.createElement('strong');
    title.textContent = `${item.kind === 'session' ? 'SESSION' : 'FINAL PHOTO'} · ${item.session_id}`;
    const details = document.createElement('small');
    details.textContent = `Last modified ${new Date(item.last_modified).toLocaleString()} · ${item.file_count} files · ${formatRetentionBytes(item.size_bytes)}`;
    const location = document.createElement('code');
    location.textContent = item.path;
    row.append(title, details, location);
    candidates.append(row);
  }

  if (preview.truncated) {
    const note = document.createElement('p');
    note.textContent = `Safety limit: showing the first ${preview.candidates.length} of ${preview.candidate_count} candidates. Apply is disabled because every deletion path must be reviewed here. Use the retention-cleanup CLI to inspect the full plan.`;
    candidates.append(note);
  }
  byId('retention-digest').textContent = preview.candidate_count > 0
    ? `Review token: ${preview.plan_digest}`
    : 'This preview contains no deletion candidates.';
  byId('apply-retention').disabled = appState.retentionBusy || preview.disabled || preview.truncated || preview.candidate_count < 1;
}

async function previewRetentionCleanup() {
  if (appState.retentionBusy) return;
  const sessionDays = Number(byId('settings-session-retention').value);
  const outputDays = Number(byId('settings-output-retention').value);
  if (sessionDays !== Number(appState.settings?.session_retention_days || 0) ||
      outputDays !== Number(appState.settings?.output_retention_days || 0)) {
    setRetentionWarning('Save the retention policy first. Preview always uses the saved local policy, not unsaved form values.');
    return;
  }
  setRetentionWarning('');
  byId('retention-preview').classList.add('hidden');
  setRetentionBusy(true);
  try {
    const preview = await PreviewRetentionCleanup();
    renderRetentionPreview(preview);
  } catch (error) {
    appState.retentionPreview = null;
    setRetentionWarning(`Could not build a read-only cleanup preview: ${error}`);
  } finally {
    setRetentionBusy(false);
    if (appState.retentionPreview) {
      byId('apply-retention').disabled = appState.retentionPreview.disabled ||
        appState.retentionPreview.truncated || appState.retentionPreview.candidate_count < 1;
    }
  }
}

async function discardRetentionPreview() {
  if (appState.retentionBusy) return;
  try {
    await DiscardRetentionPreview();
    appState.retentionPreview = null;
    byId('retention-preview').classList.add('hidden');
    setRetentionWarning('');
  } catch (error) {
    setRetentionWarning(`Could not discard the preview: ${error}`);
  }
}

async function applyRetentionCleanup() {
  const preview = appState.retentionPreview;
  if (appState.retentionBusy || !preview || preview.disabled || preview.truncated || preview.candidate_count < 1) return;
  if (Number(byId('settings-session-retention').value) !== preview.session_retention_days ||
      Number(byId('settings-output-retention').value) !== preview.output_retention_days) {
    void DiscardRetentionPreview().catch(() => {});
    appState.retentionPreview = null;
    byId('retention-preview').classList.add('hidden');
    setRetentionWarning('The retention policy has changed since this preview. Save it and generate a new preview before applying.');
    return;
  }
  const approved = window.confirm(
    `Permanently remove ${preview.candidate_count} expired local folders (${preview.total_files} files, ${formatRetentionBytes(preview.total_bytes)})?\n\nOnly the reviewed candidates are eligible. This cannot be undone from PhotoBooth. Backups or filesystem snapshots may still retain copies.`
  );
  if (!approved) return;

  setRetentionWarning('');
  setRetentionBusy(true);
  try {
    const result = await ApplyRetentionCleanup(preview.plan_digest);
    appState.retentionPreview = null;
    byId('retention-preview').classList.add('hidden');
    showToast(`Cleanup complete: removed ${result.removed_candidates} folders, ${result.removed_files} files (${formatRetentionBytes(result.removed_bytes)}).`);
  } catch (error) {
    appState.retentionPreview = null;
    byId('retention-preview').classList.add('hidden');
    setRetentionWarning(`Cleanup did not complete cleanly: ${error}. Generate a new preview and inspect the remaining data before trying again.`);
  } finally {
    setRetentionBusy(false);
  }
}

function setPackageWarning(message) {
  const warning = byId('package-warning');
  warning.textContent = message || '';
  warning.classList.toggle('hidden', !message);
}

function clearPackageCandidate() {
  appState.framePackageCandidate = null;
  byId('frame-package-candidate').replaceChildren();
  byId('frame-package-candidate').classList.add('hidden');
  byId('install-frame-package').disabled = true;
}

function renderPackageCandidate(candidate) {
  const root = byId('frame-package-candidate');
  root.replaceChildren();
  root.classList.remove('hidden');
  const title = document.createElement('strong');
  title.textContent = `${candidate.info.name} · ${candidate.info.package_version}`;
  const details = document.createElement('p');
  details.textContent = `ID: ${candidate.info.package_id} · ${candidate.info.slot_count} photo slots · ${candidate.info.author} · License: ${candidate.info.license}`;
  const status = document.createElement('small');
  if (candidate.installed || candidate.info.already_installed) {
    status.textContent = 'Installed locally and verified. This package is not automatically activated.';
  } else {
    status.textContent = candidate.info.has_preview
      ? 'Validation passed. A preview image is included. Nothing has been installed or activated yet.'
      : 'Validation passed. Nothing has been installed or activated yet.';
  }
  root.append(title, details, status);
  byId('install-frame-package').disabled = false;
}

function setPackageBusy(busy) {
  appState.packageBusy = busy;
  for (const id of ['browse-frame-package', 'validate-frame-package', 'refresh-frame-packages', 'rollback-frame']) {
    byId(id).disabled = busy || (id === 'rollback-frame' && !appState.framePackageState?.can_rollback);
  }
  const path = byId('frame-package-path').value.trim();
  byId('validate-frame-package').disabled = busy || !path;
  byId('install-frame-package').disabled = busy || !appState.framePackageCandidate ||
    appState.framePackageCandidate.path !== path;
  // Prevent rapid repeated activate/remove clicks while a backend operation is
  // writing the station profile or moving local package files.
  for (const button of document.querySelectorAll('.frame-package-card button')) {
    if (busy) button.disabled = true;
  }
  if (!busy && appState.framePackageState) {
    renderFramePackageState(appState.framePackageState);
  }
}

function renderFramePackageState(state) {
  appState.framePackageState = state;
  byId('active-frame-path').textContent = `Active frame: ${state.active_frame || 'Not configured'}`;
  byId('rollback-frame').disabled = appState.packageBusy || !state.can_rollback;
  if (state.load_warning) setPackageWarning(state.load_warning);
  const list = byId('frame-package-list');
  list.replaceChildren();
  if (!state.packages?.length) {
    const empty = document.createElement('p');
    empty.className = 'package-empty';
    empty.textContent = 'No installed frame packages yet. Choose a .pbframe package, validate it, then install it locally.';
    list.append(empty);
    return;
  }
  for (const item of state.packages) {
    const card = document.createElement('article');
    card.className = 'frame-package-card';
    const main = document.createElement('div');
    main.className = 'frame-package-card-main';
    const name = document.createElement('strong');
    name.textContent = `${item.name} · ${item.package_version}`;
    const details = document.createElement('p');
    details.textContent = `${item.package_id} · ${item.slot_count} photo slots · ${item.author} · ${item.license}`;
    const assets = document.createElement('small');
    assets.textContent = item.has_preview ? 'Verified · preview included' : 'Verified local package';
    main.append(name, details, assets);
    const actions = document.createElement('div');
    actions.className = 'frame-package-card-actions';
    const status = document.createElement('span');
    status.className = item.is_active ? 'package-status is-active' : 'package-status';
    status.textContent = item.is_active ? 'ACTIVE' : 'INSTALLED';
    const activate = document.createElement('button');
    activate.type = 'button';
    activate.className = 'secondary-button';
    activate.textContent = item.is_active ? 'Currently active' : 'Activate';
    activate.disabled = appState.packageBusy || item.is_active;
    activate.addEventListener('click', () => activateFramePackage(item));

    const uninstall = document.createElement('button');
    uninstall.type = 'button';
    uninstall.className = 'secondary-button';
    uninstall.textContent = 'Remove';
    uninstall.disabled = appState.packageBusy || item.is_active;
    uninstall.title = item.is_active
      ? 'The active frame cannot be removed.'
      : 'Remove this installed package version from local storage.';
    uninstall.addEventListener('click', () => uninstallFramePackage(item));
    actions.append(status, activate, uninstall);
    card.append(main, actions);
    list.append(card);
  }
}

async function refreshFramePackageState() {
  try {
    renderFramePackageState(await GetFramePackageState());
  } catch (error) {
    setPackageWarning(`Could not verify installed frame packages: ${error}`);
    byId('frame-package-list').replaceChildren();
    const failure = document.createElement('p');
    failure.className = 'package-empty';
    failure.textContent = 'The local package library could not be verified. Do not activate a package until this error is resolved.';
    byId('frame-package-list').append(failure);
    byId('rollback-frame').disabled = true;
  }
}

async function browseFramePackage() {
  try {
    const path = await BrowseFramePackage();
    if (!path) return;
    byId('frame-package-path').value = path;
    clearPackageCandidate();
    setPackageWarning('');
    byId('validate-frame-package').disabled = false;
  } catch (error) {
    setPackageWarning(`Could not open the package picker: ${error}`);
  }
}

async function validateFramePackage() {
  const path = byId('frame-package-path').value.trim();
  if (!path) {
    setPackageWarning('Choose a local .pbframe file first.');
    return;
  }
  const button = byId('validate-frame-package');
  button.disabled = true;
  byId('install-frame-package').disabled = true;
  setPackageWarning('');
  clearPackageCandidate();
  try {
    const info = await ValidateFramePackage(path);
    appState.framePackageCandidate = { path, info };
    renderPackageCandidate(appState.framePackageCandidate);
    showToast('Frame package validated. It has not been installed.');
  } catch (error) {
    setPackageWarning(String(error));
  } finally {
    button.disabled = false;
    setPackageBusy(false);
  }
}

async function installFramePackage() {
  const path = byId('frame-package-path').value.trim();
  const candidate = appState.framePackageCandidate;
  if (!candidate || candidate.path !== path) {
    setPackageWarning('Validate the selected package again before installing it.');
    return;
  }
  setPackageBusy(true);
  setPackageWarning('');
  try {
    const installed = await InstallFramePackage(path);
    appState.framePackageCandidate = null;
    renderPackageCandidate({ path, info: installed, installed: true });
    byId('install-frame-package').disabled = true;
    showToast(installed.already_installed
      ? 'This exact frame package version is already installed.'
      : 'Frame package installed locally. It is not active yet.');
    await refreshFramePackageState();
  } catch (error) {
    setPackageWarning(String(error));
  } finally {
    setPackageBusy(false);
    if (appState.framePackageState) renderFramePackageState(appState.framePackageState);
  }
}

async function uninstallFramePackage(item) {
  if (appState.packageBusy || item.is_active) return;
  const approved = window.confirm(
    `Remove “${item.name}” version ${item.package_version} from this computer?\n\nThis only removes the installed package. It cannot be undone. The app will refuse if the version is still needed by rollback.`
  );
  if (!approved) return;
  setPackageBusy(true);
  setPackageWarning('');
  try {
    await UninstallFramePackage(item.package_id, item.package_version);
    clearPackageCandidate();
    await refreshFramePackageState();
    showToast(`Removed “${item.name}” version ${item.package_version} from local storage.`);
  } catch (error) {
    setPackageWarning(String(error));
  } finally {
    setPackageBusy(false);
    if (appState.framePackageState) renderFramePackageState(appState.framePackageState);
  }
}

async function activateFramePackage(item) {
  if (appState.packageBusy || item.is_active) return;
  if (updateStationDirty()) { setPackageWarning('Save or discard station settings before activating a frame.'); return; }
  const approved = window.confirm(
    `Activate “${item.name}” version ${item.package_version}?\n\nThe frame requires ${item.slot_count} selected photos. Your capture quota stays unchanged, and the current frame will be saved for rollback.`
  );
  if (!approved) return;
  setPackageBusy(true);
  setPackageWarning('');
  try {
    const saved = await ActivateFramePackage(item.package_id, item.package_version);
    populateSettingsForm(saved);
    appState.session = await CurrentPhotoSession();
    clearPackageCandidate();
    await refreshFramePackageState();
    showToast(`Activated “${item.name}” with ${item.slot_count} photo slots.`);
  } catch (error) {
    // If config persistence succeeded but the final rollback-record commit was
    // interrupted, refresh reads the persisted profile and recovers pending state.
    try { populateSettingsForm(await GetPlayerSettings()); } catch {}
    await refreshFramePackageState();
    setPackageWarning(String(error));
  } finally {
    setPackageBusy(false);
    if (appState.framePackageState) renderFramePackageState(appState.framePackageState);
  }
}

async function rollbackActiveFrame() {
  if (appState.packageBusy || !appState.framePackageState?.can_rollback) return;
  if (updateStationDirty()) { setPackageWarning('Save or discard station settings before rolling back a frame.'); return; }
  if (!window.confirm('Restore the previously active frame? The current frame will stop being active, but its package will stay installed.')) return;
  setPackageBusy(true);
  setPackageWarning('');
  try {
    const saved = await RollbackActiveFrame();
    populateSettingsForm(saved);
    appState.session = await CurrentPhotoSession();
    clearPackageCandidate();
    await refreshFramePackageState();
    showToast('Previous frame restored. Installed packages were kept.');
  } catch (error) {
    try { populateSettingsForm(await GetPlayerSettings()); } catch {}
    await refreshFramePackageState();
    setPackageWarning(String(error));
  } finally {
    setPackageBusy(false);
    if (appState.framePackageState) renderFramePackageState(appState.framePackageState);
  }
}

function renderCustomerReady(config) {
  if (!config) return;
  appState.customerFlow = config;
  const count = Number(config.photo_count) || 3;
  byId('customer-ready-title').textContent = 'Ready for your photos';
  const steps = [
    `${count} ${count === 1 ? 'photo' : 'photos'}`,
    config.timed_photo_session ? 'Take each photo when you are ready' : 'Photos are captured automatically',
    config.output_editing ? 'Choose your favourites and a frame' : 'Your frame is prepared automatically',
    config.local_save ? 'Saved on this booth' : '',
  ].filter(Boolean);
  byId('customer-ready-details').textContent = steps.join(' · ');
  byId('start-session').textContent = 'Start photo session';
  byId('start-session').disabled = false;
}

async function refreshCustomerReady() {
  try {
    renderCustomerReady(await GetCustomerFlowConfig());
  } catch (error) {
    byId('customer-ready-title').textContent = 'Photo booth is not ready';
    byId('customer-ready-details').textContent = 'Please ask the booth operator to check the station settings.';
    byId('start-session').disabled = true;
    console.error('Could not load customer flow configuration:', error);
  }
}

async function startPhotoSession(demo = false) {
  try {
    const session = demo ? await StartDemoPhotoSession() : await StartPhotoSession();
    updatePhotoSession(session);
  } catch (error) {
    showToast(`Could not start photo session: ${error}`);
    void ensureCameraPreview();
  }
}

async function continuePhotoSession() {
  if (!appState.session) return;
  try {
    updatePhotoSession(await ContinuePhotoSession(appState.session.token));
  } catch (error) {
    showToast(`Could not continue session: ${error}`);
  }
}

async function restartPhotoSession() {
  if (!appState.session) return;
  try {
    updatePhotoSession(await RestartPhotoSession(appState.session.token));
  } catch (error) {
    showToast(`Could not start a fresh session: ${error}`);
  }
}

async function triggerTimedPhoto(event) {
  if (!appState.session?.token) return;
  const source = event?.pointerType === 'touch' ? 'touch' : 'mouse';
  const button = byId('trigger-photo');
  button.disabled = true;
  try {
    await TriggerPhotoCapture(appState.session.token, source);
  } catch (error) {
    showToast(`Could not take a photo: ${error}`);
    updatePhotoSession(await CurrentPhotoSession());
  }
}

async function finishTimedPhotoSession() {
  if (!appState.session?.token) return;
  byId('end-photo-session').disabled = true;
  try {
    await EndPhotoSession(appState.session.token);
    byId('capture-message').textContent = 'Finishing your session. Preparing your photos…';
  } catch (error) {
    showToast(`Could not finish the session: ${error}`);
    updatePhotoSession(await CurrentPhotoSession());
  }
}

async function cancelPhotoSession() {
  if (!appState.session) return;
  try {
    await CancelPhotoSession(appState.session.token);
  } catch (error) {
    showToast(`Could not cancel session: ${error}`);
  }
}

async function dismissPhotoSession() {
  try {
    updatePhotoSession(await DismissPhotoSession(appState.session?.token || ''));
  } catch (error) {
    showToast(`Could not return to the start screen: ${error}`);
  }
}

async function openOutputFolder() {
  if (!appState.session?.token) return;
  try {
    await OpenPhotoOutputFolder(appState.session.token);
  } catch (error) {
    showToast(`Could not open the saved photo: ${error}`);
  }
}

async function retryPhotoOutput() {
  if (!appState.session?.token || byId('retry-save').disabled) return;
  const button = byId('retry-save');
  button.disabled = true;
  button.textContent = 'Saving…';
  try {
    updatePhotoSession(await RetryPhotoOutput(appState.session.token));
    showToast('The final photo was saved locally.');
  } catch (error) {
    try {
      updatePhotoSession(await CurrentPhotoSession());
    } catch {}
    showToast(`Local save retry failed: ${error}`);
  }
}

byId('start-session').addEventListener('click', () => startPhotoSession(false));
byId('start-demo-session').addEventListener('click', () => startPhotoSession(true));
byId('cancel-session').addEventListener('click', cancelPhotoSession);
byId('trigger-photo').addEventListener('click', triggerTimedPhoto);
byId('end-photo-session').addEventListener('click', finishTimedPhotoSession);
byId('continue-session').addEventListener('click', continuePhotoSession);
byId('restart-session').addEventListener('click', restartPhotoSession);
byId('exit-failed-session').addEventListener('click', dismissPhotoSession);
byId('retry-save').addEventListener('click', retryPhotoOutput);
byId('new-session').addEventListener('click', dismissPhotoSession);
byId('editing-photo-grid').addEventListener('click', (event) => {
  const button = event.target.closest('button[data-photo-id]');
  if (button) toggleEditingPhoto(button.dataset.photoId);
});
byId('editing-frame-list').addEventListener('click', (event) => {
  const button = event.target.closest('button[data-frame-id]');
  if (button) chooseEditingFrame(button.dataset.frameId);
});
byId('editing-filter-list').addEventListener('click', (event) => {
  const button = event.target.closest('button[data-filter-id]');
  if (button) chooseEditingFilter(button.dataset.filterId || '');
});
byId('editing-preview-button').addEventListener('click', previewEditingSelection);
byId('editing-retry-load').addEventListener('click', () => { void loadEditingOptions(true); });
byId('editing-confirm-button').addEventListener('click', confirmEditingSelection);
byId('operator-entry-gesture').addEventListener('click', handleOperatorEntryGesture);
document.addEventListener('keydown', (event) => {
  const authOpen = !byId('operator-auth-overlay').classList.contains('hidden');
  if (!authOpen && !appState.operatorMode && appState.currentView === 'idle' && event.ctrlKey && event.altKey && event.key.toLowerCase() === 'o') {
    event.preventDefault();
    void beginOperatorLogin();
  } else if (authOpen && !event.ctrlKey && !event.altKey && !event.metaKey) {
    if (/^[0-9]$/.test(event.key)) { event.preventDefault(); addOperatorPINDigit(event.key); }
    else if (event.key === 'Backspace') { event.preventDefault(); appState.operatorPin = appState.operatorPin.slice(0, -1); setOperatorAuthError(''); renderOperatorPIN(); }
    else if (event.key === 'Escape') { event.preventDefault(); closeOperatorLogin(); }
    else if (event.key === 'Tab') {
      const buttons = [...byId('operator-auth-overlay').querySelectorAll('button:not([disabled])')].filter((button) => button.offsetParent !== null);
      if (buttons.length && (event.shiftKey && document.activeElement === buttons[0] || !event.shiftKey && document.activeElement === buttons[buttons.length - 1])) {
        event.preventDefault();
        (event.shiftKey ? buttons[buttons.length - 1] : buttons[0]).focus();
      }
    }
  }
});
document.querySelector('.operator-nav').addEventListener('click', (event) => {
  const button = event.target.closest('button[data-settings-target]');
  if (!button) return;
  const target = byId(button.dataset.settingsTarget);
  if (target instanceof HTMLDetailsElement) target.open = true;
  target.scrollIntoView({ block: 'start' });
});
byId('restore-station-draft').addEventListener('click', () => {
  if (!lockedStationDraft) return;
  const result = inspectDraft(lockedStationDraft, JSON.parse(stationFormValue()));
  stationDraftConflict = false;
  byId('settings-capture').inert = false;
  document.querySelector('.module-settings').inert = false;
  lockedStationDraft = null;
  byId('station-draft-conflict').classList.add('hidden');
  setStationFormValues(result.merged);
  setSettingsWarning('');
});
byId('discard-station-draft').addEventListener('click', () => {
  stationDraftConflict = false;
  byId('settings-capture').inert = false;
  document.querySelector('.module-settings').inert = false;
  lockedStationDraft = null;
  byId('station-draft-conflict').classList.add('hidden');
  setSettingsWarning('');
  updateStationDirty();
});
byId('restore-network-draft').addEventListener('click', () => {
  if (!lockedNetworkDraft) return;
  const draft = lockedNetworkDraft;
  const select = byId('lan-delivery-interface');
  if (draft.key && !appState.lanInterfaces.some((item) => lanInterfaceKey(item) === draft.key)) {
    byId('operator-network').open = true;
    setLANDeliveryWarning('The previous network is no longer available. Connect it and refresh, or discard the previous LAN edits.');
    byId('operator-network').scrollIntoView({ block: 'start' });
    return;
  }
  select.value = draft.key;
  byId('lan-link-expiry').value = draft.expiry;
  byId('lan-download-limit').value = draft.limit;
  byId('lan-delivery-http-risk').checked = false;
  lockedNetworkDraft = null;
  byId('network-draft-notice').classList.add('hidden');
  byId('operator-network').open = true;
  renderLANDeliverySelection();
  setLANDeliveryWarning('Review these restored values and acknowledge the HTTP risk again before saving.');
  byId('operator-network').scrollIntoView({ block: 'start' });
});
byId('discard-network-draft').addEventListener('click', () => {
  lockedNetworkDraft = null;
  byId('network-draft-notice').classList.add('hidden');
});
byId('restore-maintenance-draft').addEventListener('click', () => {
  if (!lockedMaintenanceDraft) return;
  const draft = lockedMaintenanceDraft;
  if (draft.adapter && !appState.smbAdminInterfaces.some((item) => item.interface_alias === draft.adapter)) {
    byId('operator-network').open = true;
    setSmbAdminWarning('The previous adapter is unavailable. Reconnect it and refresh, or discard the previous inputs.');
    byId('operator-network').scrollIntoView({ block: 'start' });
    return;
  }
  byId('smb-admin-interface').value = draft.adapter;
  populateSmbAdminLocalAddresses();
  const localSelect = byId('smb-admin-local-address');
  if (draft.local && ![...localSelect.options].some((item) => item.value === draft.local)) {
    byId('operator-network').open = true;
    setSmbAdminWarning('The previous booth address is unavailable. Refresh the adapter or discard the previous inputs.');
    byId('operator-network').scrollIntoView({ block: 'start' });
    return;
  }
  localSelect.value = draft.local;
  byId('smb-admin-remote-addresses').value = draft.remote;
  lockedMaintenanceDraft = null;
  byId('maintenance-draft-notice').classList.add('hidden');
  byId('operator-network').open = true;
  setSmbAdminWarning('Review the restored inputs. No remote administration changes have been made.');
  byId('operator-network').scrollIntoView({ block: 'start' });
});
byId('discard-maintenance-draft').addEventListener('click', () => {
  lockedMaintenanceDraft = null;
  byId('maintenance-draft-notice').classList.add('hidden');
});
for (const id of stationSettingIDs) {
  byId(id).addEventListener('input', updateStationDirty);
  byId(id).addEventListener('change', updateStationDirty);
}
byId('operator-auth-cancel').addEventListener('click', closeOperatorLogin);
byId('operator-auth-submit').addEventListener('click', submitOperatorLogin);
byId('operator-exit-app').addEventListener('click', exitPhotoBooth);
byId('change-operator-pin').addEventListener('click', changeOperatorPIN);
byId('refresh-export-list').addEventListener('click', refreshExportablePhotos);
byId('operator-keypad').addEventListener('click', (event) => {
  const button = event.target.closest('button');
  if (!button) return;
  if (button.dataset.pinKey) addOperatorPINDigit(button.dataset.pinKey);
  if (button.dataset.pinAction === 'clear') {
    appState.operatorPin = '';
    setOperatorAuthError('');
    renderOperatorPIN();
  }
  if (button.dataset.pinAction === 'backspace') {
    appState.operatorPin = appState.operatorPin.slice(0, -1);
    setOperatorAuthError('');
    renderOperatorPIN();
  }
});
byId('browse-frame').addEventListener('click', browseFrameConfig);
byId('settings-frame-template').addEventListener('change', (event) => {
  if (event.target.value) {
    byId('settings-frame-path').value = event.target.value;
    updateStationDirty();
    showToast('Frame template selected. Save settings to activate it.');
  }
});
for (const id of ['module-payment-enabled', 'module-photo-session-enabled', 'module-output-editing-enabled', 'module-save-export-enabled']) {
  byId(id).addEventListener('change', (event) => { event.target.nextElementSibling.textContent = event.target.checked ? 'ON' : 'OFF'; });
}
byId('save-settings').addEventListener('click', saveSettings);
byId('cancel-settings').addEventListener('click', cancelSettings);
byId('refresh-smb-admin').addEventListener('click', refreshSmbAdminState);
byId('refresh-lan-delivery').addEventListener('click', refreshLANDelivery);
byId('lan-delivery-interface').addEventListener('change', () => {
  byId('lan-delivery-http-risk').checked = false;
  renderLANDeliverySelection();
});
byId('lan-delivery-http-risk').addEventListener('change', renderLANDeliverySelection);
byId('lan-link-expiry').addEventListener('input', renderLANDeliverySelection);
byId('lan-download-limit').addEventListener('input', renderLANDeliverySelection);
byId('save-lan-delivery').addEventListener('click', saveLANDelivery);
byId('toggle-lan-listener').addEventListener('click', toggleLANListener);
byId('smb-admin-interface').addEventListener('change', populateSmbAdminLocalAddresses);
byId('enable-smb-admin').addEventListener('click', enableSmbRemoteAdmin);
byId('disable-smb-admin').addEventListener('click', disableSmbRemoteAdmin);
byId('browse-frame-package').addEventListener('click', browseFramePackage);
byId('validate-frame-package').addEventListener('click', validateFramePackage);
byId('install-frame-package').addEventListener('click', installFramePackage);
byId('refresh-frame-packages').addEventListener('click', refreshFramePackageState);
byId('rollback-frame').addEventListener('click', rollbackActiveFrame);
byId('preview-retention').addEventListener('click', previewRetentionCleanup);
byId('cancel-retention').addEventListener('click', discardRetentionPreview);
byId('apply-retention').addEventListener('click', applyRetentionCleanup);
for (const id of ['settings-session-retention', 'settings-output-retention']) {
  byId(id).addEventListener('input', () => {
    if (!appState.retentionPreview || appState.retentionBusy) return;
    void DiscardRetentionPreview().catch(() => {});
    appState.retentionPreview = null;
    byId('retention-preview').classList.add('hidden');
    setRetentionWarning('Retention settings changed. Save the policy and preview again before cleanup.');
  });
}
byId('frame-package-path').addEventListener('input', () => {
  clearPackageCandidate();
  setPackageWarning('');
  byId('validate-frame-package').disabled = !byId('frame-package-path').value.trim();
});
document.addEventListener('pointerdown', () => { void notifyOperatorActivity(); }, true);
document.addEventListener('keydown', () => { void notifyOperatorActivity(); }, true);
EventsOn('photo-session', updatePhotoSession);
EventsOn('operator-mode-locked', handleOperatorModeLocked);
EventsOn('camera-preview-status', updateCameraPreviewStatus);
EventsOn('camera-preview-frame', updateCameraPreviewFrame);
EventsOn('photo-session-camera-preview-frame', updateSessionCameraPreviewFrame);
byId('retry-camera-preview').addEventListener('click', ensureCameraPreview);

(async () => {
  try {
    appState.benchmark = await IsBenchmarkMode();
    byId('diagnostic-statusbar').classList.toggle('hidden', !appState.benchmark);
    appState.bridge = await Ready();
    await refreshCustomerReady();
    updateKioskMode(await IsKioskMode());
    updatePhotoSession(await CurrentPhotoSession());
    byId('startup-ms').textContent = `${appState.bridge.startup_to_ready_ms.toFixed(1)} ms`;
    byId('go-version').textContent = appState.bridge.go_version;
    byId('bridge-p95').textContent = 'measuring…';
    bridgeStatus('GO BINDING READY');
    if (appState.benchmark) {
      await runBridgeBenchmark();
    }
  } catch (error) {
    bridgeStatus('BRIDGE ERROR');
    byId('start-session').disabled = true;
    byId('customer-ready-title').textContent = 'Photo booth is not ready';
    byId('customer-ready-details').textContent = 'Please ask the booth operator for help.';
    console.error('Go bridge unavailable:', error);
  }
})();
