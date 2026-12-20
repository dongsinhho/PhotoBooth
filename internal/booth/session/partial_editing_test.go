package session

import "testing"

func TestCapturesCompleteForEditingRequiresFinalizedMatchingTimedSession(t *testing.T) {
	base := Manifest{Version: ModularManifestVersion, ExpectedShots: 3, CompletedShots: 2,
		ProfileSnapshot: &ModularProfileSnapshot{Modules: ModuleSettingsSnapshot{OutputEditing: ModulePolicySnapshot{Enabled: true}}},
		PhotoSession:    &PhotoSessionRuntimeSnapshot{Status: PhotoSessionFinalized, SuccessfulStillPhotos: 2}}
	if !CapturesCompleteForEditing(base) {
		t.Fatal("finalized partial timed session should be eligible")
	}
	for _, change := range []func(*Manifest){
		func(m *Manifest) { m.PhotoSession = nil },
		func(m *Manifest) { rt := *m.PhotoSession; rt.Status = PhotoSessionActive; m.PhotoSession = &rt },
		func(m *Manifest) { rt := *m.PhotoSession; rt.SuccessfulStillPhotos = 1; m.PhotoSession = &rt },
		func(m *Manifest) { m.CompletedShots = 0 },
		func(m *Manifest) { m.Version = LegacyManifestVersion },
	} {
		m := base
		change(&m)
		if CapturesCompleteForEditing(m) {
			t.Fatalf("invalid partial session accepted: %+v", m)
		}
	}
}
