package delivery

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func allowTestNetwork(t *testing.T, handler *HTTPHandler) {
	t.Helper()
	_, network, err := net.ParseCIDR("192.168.1.0/24")
	if err != nil {
		t.Fatal(err)
	}
	if err := handler.SetAllowedClientNetwork(network); err != nil {
		t.Fatal(err)
	}
}

func testJPEG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buffer bytes.Buffer
	if err := jpeg.Encode(&buffer, img, nil); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestGrantStorePersistsDigestOnlyAndExpiresAcrossRestart(t *testing.T) {
	root := t.TempDir()
	artifact := filepath.Join(root, "photo.jpg")
	if err := os.WriteFile(artifact, testJPEG(t), 0o600); err != nil {
		t.Fatal(err)
	}
	storePath := filepath.Join(root, "state", "grants.json")
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	store, err := OpenGrantStore(storePath)
	if err != nil {
		t.Fatal(err)
	}
	grant, token, err := store.Create("session_123", "final_photo", artifact, DefaultGrantTTL, now)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(storePath)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte(token)) || bytes.Contains(data, []byte(artifact)) {
		t.Fatal("grant store must not persist bearer token or artifact path")
	}
	reopened, err := OpenGrantStore(storePath)
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := reopened.Resolve(token, now.Add(time.Minute))
	if err != nil || resolved.ID != grant.ID {
		t.Fatalf("resolve persisted grant: grant=%+v err=%v", resolved, err)
	}
	if _, err := reopened.Resolve(token, grant.ExpiresAt); err == nil {
		t.Fatal("expired grant was accepted")
	}
}

func TestGrantStoreRejectsInvalidArtifactAndBoundsLifetime(t *testing.T) {
	root := t.TempDir()
	store, err := OpenGrantStore(filepath.Join(root, "grants.json"))
	if err != nil {
		t.Fatal(err)
	}
	artifact := filepath.Join(root, "photo.jpg")
	if err := os.WriteFile(artifact, testJPEG(t), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Create("session_123", "final_photo", artifact, MaxGrantTTL+time.Second, time.Now()); err == nil {
		t.Fatal("grant lifetime over 24 hours was accepted")
	}
	link := filepath.Join(root, "link.jpg")
	if err := os.Symlink(artifact, link); err == nil {
		if _, _, err := store.Create("session_123", "final_photo", link, DefaultGrantTTL, time.Now()); err == nil {
			t.Fatal("symlink artifact was accepted")
		}
	}
}

func TestGrantDownloadLimitPersistsPerGrant(t *testing.T) {
	root := t.TempDir()
	artifact := filepath.Join(root, "photo.jpg")
	if err := os.WriteFile(artifact, testJPEG(t), 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "grants.json")
	store, err := OpenGrantStore(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for _, invalid := range []int{0, -1, MaxDownloadLimit + 1} {
		if _, _, err := store.CreateWithLimit("session_123", "final_photo", artifact, time.Minute, invalid, now); err == nil {
			t.Fatalf("accepted limit %d", invalid)
		}
	}
	grant, token, err := store.CreateWithLimit("session_123", "final_photo", artifact, 45*time.Minute, 5, now)
	if err != nil {
		t.Fatal(err)
	}
	if grant.MaxDownloads != 5 || !grant.ExpiresAt.Equal(now.Add(45*time.Minute)) {
		t.Fatalf("unexpected policy: %+v", grant)
	}
	for i := 0; i < 5; i++ {
		store, err = OpenGrantStore(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.Resolve(token, now); err != nil {
			t.Fatalf("download %d: %v", i+1, err)
		}
	}
	store, err = OpenGrantStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Resolve(token, now); !errors.Is(err, ErrGrantUnavailable) {
		t.Fatalf("quota not enforced after restart: %v", err)
	}
}

func TestLegacyGrantDefaultsToThreeDownloads(t *testing.T) {
	root := t.TempDir()
	artifact := filepath.Join(root, "photo.jpg")
	if err := os.WriteFile(artifact, testJPEG(t), 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "grants.json")
	store, err := OpenGrantStore(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	grant, token, err := store.Create("session_123", "final_photo", artifact, time.Minute, now)
	if err != nil {
		t.Fatal(err)
	}
	grant.MaxDownloads = 0
	store.grants[grant.ID] = grant
	if err := store.persistLocked(); err != nil {
		t.Fatal(err)
	}
	store, err = OpenGrantStore(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, err := store.Resolve(token, now); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.Resolve(token, now); !errors.Is(err, ErrGrantUnavailable) {
		t.Fatalf("legacy quota: %v", err)
	}
}

func TestGrantStoreRejectsNonJPEGArtifacts(t *testing.T) {
	root := t.TempDir()
	artifact := filepath.Join(root, "not-a-photo.jpg")
	if err := os.WriteFile(artifact, []byte("not a jpeg"), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := OpenGrantStore(filepath.Join(root, "grants.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Create("session_123", "final_photo", artifact, DefaultGrantTTL, time.Now()); err == nil {
		t.Fatal("non-JPEG artifact was accepted")
	}
}

func TestHTTPHandlerStreamsOnlyExactFinalizedArtifact(t *testing.T) {
	root := t.TempDir()
	artifact := filepath.Join(root, "photo.jpg")
	payload := testJPEG(t)
	if err := os.WriteFile(artifact, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := OpenGrantStore(filepath.Join(root, "grants.json"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	_, token, err := store.Create("session_123", "final_photo", artifact, DefaultGrantTTL, now)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewHTTPHandler(store, func(sessionID, artifactID string) (string, error) {
		if sessionID != "session_123" || artifactID != "final_photo" {
			t.Fatal("resolver received unexpected artifact scope")
		}
		return artifact, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	allowTestNetwork(t, handler)
	handler.Now = func() time.Time { return now.Add(time.Second) }
	request := httptest.NewRequest("GET", "/d/"+token, nil)
	request.RemoteAddr = "192.168.1.20:40000"
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != 200 || !bytes.Equal(response.Body.Bytes(), payload) {
		t.Fatalf("unexpected response: status=%d body=%q", response.Code, response.Body.Bytes())
	}
	if response.Header().Get("Content-Disposition") == "" || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("download response is missing safe headers")
	}
	for _, bad := range []string{"/", "/d/" + token + "?session=session_123", "/d/" + strings.Repeat("x", 64) + "/extra"} {
		req := httptest.NewRequest("GET", bad, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != 404 {
			t.Fatalf("unexpected route %q status %d", bad, rec.Code)
		}
	}
}

func TestHTTPHandlerRejectsArtifactMutationAndRevokedGrant(t *testing.T) {
	root := t.TempDir()
	artifact := filepath.Join(root, "photo.jpg")
	if err := os.WriteFile(artifact, testJPEG(t), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := OpenGrantStore(filepath.Join(root, "grants.json"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	grant, token, err := store.Create("session_123", "final_photo", artifact, DefaultGrantTTL, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(artifact, []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	handler, _ := NewHTTPHandler(store, func(string, string) (string, error) { return artifact, nil })
	allowTestNetwork(t, handler)
	allowTestNetwork(t, handler)
	handler.Now = func() time.Time { return now.Add(time.Second) }
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/d/"+token, nil))
	if rec.Code != 404 {
		t.Fatalf("mutated artifact should be hidden, got %d", rec.Code)
	}
	if err := store.Revoke(grant.ID, now.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/d/"+token, nil))
	if rec.Code != 404 {
		t.Fatalf("revoked grant should be hidden, got %d", rec.Code)
	}
}

func TestHTTPHandlerRateLimitsByRemoteClient(t *testing.T) {
	root := t.TempDir()
	artifact := filepath.Join(root, "photo.jpg")
	if err := os.WriteFile(artifact, testJPEG(t), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := OpenGrantStore(filepath.Join(root, "grants.json"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if _, _, err := store.Create("session_123", "final_photo", artifact, DefaultGrantTTL, now); err != nil {
		t.Fatal(err)
	}
	handler, err := NewHTTPHandler(store, func(string, string) (string, error) { return artifact, nil })
	if err != nil {
		t.Fatal(err)
	}
	allowTestNetwork(t, handler)
	handler.Now = func() time.Time { return now }
	for i := 0; i < clientRateLimit; i++ {
		req := httptest.NewRequest("GET", "/d/"+strings.Repeat("0", 64), nil)
		req.RemoteAddr = "192.168.1.50:43210"
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		if response.Code != 404 {
			t.Fatalf("request %d: status=%d, want 404 before rate limit", i+1, response.Code)
		}
	}
	req := httptest.NewRequest("GET", "/d/"+strings.Repeat("0", 64), nil)
	req.RemoteAddr = "192.168.1.50:43210"
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	if response.Code != 429 {
		t.Fatalf("request over client limit returned %d, want 429", response.Code)
	}
}

func TestGrantDownloadQuotaIsEnforcedAcrossHandlerRequests(t *testing.T) {
	root := t.TempDir()
	artifact := filepath.Join(root, "photo.jpg")
	if err := os.WriteFile(artifact, testJPEG(t), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := OpenGrantStore(filepath.Join(root, "grants.json"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	_, token, err := store.Create("session_123", "final_photo", artifact, DefaultGrantTTL, now)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewHTTPHandler(store, func(string, string) (string, error) { return artifact, nil })
	if err != nil {
		t.Fatal(err)
	}
	allowTestNetwork(t, handler)
	handler.Now = func() time.Time { return now.Add(time.Second) }
	for attempt := 1; attempt <= 3; attempt++ {
		req := httptest.NewRequest(http.MethodGet, "/d/"+token, nil)
		req.RemoteAddr = "192.168.1.20:40000"
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		if response.Code != http.StatusOK {
			t.Fatalf("download %d returned %d, want 200", attempt, response.Code)
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/d/"+token, nil)
	req.RemoteAddr = "192.168.1.20:40000"
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	if response.Code != http.StatusNotFound {
		t.Fatalf("download over quota returned %d, want generic 404", response.Code)
	}
}

func TestHTTPHandlerRestrictsGuestToConfiguredPrivateClientNetwork(t *testing.T) {
	root := t.TempDir()
	artifact := filepath.Join(root, "photo.jpg")
	if err := os.WriteFile(artifact, testJPEG(t), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := OpenGrantStore(filepath.Join(root, "grants.json"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	_, token, err := store.Create("session_123", "final_photo", artifact, DefaultGrantTTL, now)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewHTTPHandler(store, func(string, string) (string, error) { return artifact, nil })
	if err != nil {
		t.Fatal(err)
	}
	_, allowed, err := net.ParseCIDR("192.168.1.0/24")
	if err != nil {
		t.Fatal(err)
	}
	if err := handler.SetAllowedClientNetwork(allowed); err != nil {
		t.Fatal(err)
	}
	allowTestNetwork(t, handler)
	handler.Now = func() time.Time { return now.Add(time.Second) }
	for _, client := range []struct {
		address string
		want    int
	}{
		{address: "192.168.1.20:40000", want: http.StatusOK},
		{address: "192.168.2.20:40000", want: http.StatusNotFound},
	} {
		req := httptest.NewRequest(http.MethodGet, "/d/"+token, nil)
		req.RemoteAddr = client.address
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		if response.Code != client.want {
			t.Fatalf("client %s returned %d, want %d", client.address, response.Code, client.want)
		}
	}
}

func TestGrantRevocationSurvivesStoreRestart(t *testing.T) {
	root := t.TempDir()
	artifact := filepath.Join(root, "photo.jpg")
	if err := os.WriteFile(artifact, testJPEG(t), 0o600); err != nil {
		t.Fatal(err)
	}
	storePath := filepath.Join(root, "grants.json")
	now := time.Now().UTC()
	store, err := OpenGrantStore(storePath)
	if err != nil {
		t.Fatal(err)
	}
	grant, token, err := store.Create("session_123", "final_photo", artifact, DefaultGrantTTL, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Revoke(grant.ID, now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenGrantStore(storePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.Resolve(token, now.Add(2*time.Second)); !errors.Is(err, ErrGrantUnavailable) {
		t.Fatalf("revoked grant resolved after restart: %v", err)
	}
}

func TestHTTPHandlerFailsClosedWithoutTrustedClientNetwork(t *testing.T) {
	root := t.TempDir()
	artifact := filepath.Join(root, "photo.jpg")
	if err := os.WriteFile(artifact, testJPEG(t), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := OpenGrantStore(filepath.Join(root, "grants.json"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	_, token, err := store.Create("session_123", "final_photo", artifact, DefaultGrantTTL, now)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewHTTPHandler(store, func(string, string) (string, error) { return artifact, nil })
	if err != nil {
		t.Fatal(err)
	}
	handler.Now = func() time.Time { return now.Add(time.Second) }
	request := httptest.NewRequest(http.MethodGet, "/d/"+token, nil)
	request.RemoteAddr = "192.168.1.20:40000"
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("unconfigured client network returned %d, want fail-closed 404", response.Code)
	}
}
