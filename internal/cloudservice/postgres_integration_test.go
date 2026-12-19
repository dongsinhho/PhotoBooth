package cloudservice

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Set PHOTOBOOTH_TEST_POSTGRES_URL only to a disposable test database. Each run
// creates and drops its own schema; it does not modify tables in other schemas.
func TestPostgresIdentityIsolation(t *testing.T) {
	raw := os.Getenv("PHOTOBOOTH_TEST_POSTGRES_URL")
	if raw == "" {
		t.Skip("set PHOTOBOOTH_TEST_POSTGRES_URL to a disposable PostgreSQL database")
	}
	admin, err := sql.Open("pgx", raw)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	schema := fmt.Sprintf("photobooth_test_%d", time.Now().UnixNano())
	if _, err := admin.ExecContext(ctx, `CREATE SCHEMA `+schema); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := admin.Exec(`DROP SCHEMA ` + schema + ` CASCADE`); err != nil {
			t.Errorf("drop test schema: %v", err)
		}
	}()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err := sql.Open("pgx", u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for i := 0; i < 2; i++ {
		if err := ApplyMigrations(ctx, db); err != nil {
			t.Fatalf("migration pass %d: %v", i+1, err)
		}
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("migration count=%d err=%v", count, err)
	}
	h := NewHandlerWithConfig(db, nil, "setup-test", "provision-test")
	request := func(method, path, body, token string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.RemoteAddr = "127.0.0.1:1234"
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		if path == "/v1/tenants" {
			r.Header.Set("X-PhotoBooth-Provisioning-Token", "provision-test")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	setupResults := make(chan *httptest.ResponseRecorder, 2)
	for i := 0; i < 2; i++ {
		go func() {
			setupResults <- request("POST", "/v1/setup", `{"setup_token":"setup-test","email":"first@example.test","password":"example-password-123","tenant_name":"First","store_name":"First store"}`, "")
		}()
	}
	setup, otherSetup := <-setupResults, <-setupResults
	if setup.Code != http.StatusCreated {
		setup, otherSetup = otherSetup, setup
	}
	if setup.Code != http.StatusCreated || otherSetup.Code != http.StatusConflict {
		t.Fatalf("concurrent setup statuses %d and %d", setup.Code, otherSetup.Code)
	}
	var first struct {
		Token string `json:"access_token"`
		Store string `json:"store_id"`
	}
	if err := json.Unmarshal(setup.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	second := request("POST", "/v1/tenants", `{"tenant_name":"Second","store_name":"Second store","owner_email":"second@example.test","owner_password":"example-password-456"}`, "")
	if second.Code != http.StatusCreated {
		t.Fatalf("provision status %d: %s", second.Code, second.Body.String())
	}
	var other struct {
		Token string `json:"access_token"`
		Store string `json:"store_id"`
	}
	if err := json.Unmarshal(second.Body.Bytes(), &other); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ token, own, foreign string }{{first.Token, first.Store, other.Store}, {other.Token, other.Store, first.Store}} {
		w := request("GET", "/v1/stores", "", tc.token)
		if w.Code != http.StatusOK || !bytes.Contains(w.Body.Bytes(), []byte(tc.own)) || bytes.Contains(w.Body.Bytes(), []byte(tc.foreign)) {
			t.Fatalf("store isolation failed: status %d, body %s", w.Code, w.Body.String())
		}
		w = request("GET", "/v1/stores/"+tc.foreign+"/stations", "", tc.token)
		if w.Code != http.StatusNotFound {
			t.Fatalf("cross-tenant station list returned %d", w.Code)
		}
	}
	pub, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	publicKey := base64.RawStdEncoding.EncodeToString(pub)
	enrollment := request("POST", "/v1/stations/enrollments", fmt.Sprintf(`{"display_name":"Test station","public_key":%q}`, publicKey), "")
	if enrollment.Code != http.StatusCreated {
		t.Fatalf("enrollment status %d: %s", enrollment.Code, enrollment.Body.String())
	}
	var pending struct {
		ID   string `json:"enrollment_id"`
		Code string `json:"pairing_code"`
		Poll string `json:"poll_secret"`
	}
	if err := json.Unmarshal(enrollment.Body.Bytes(), &pending); err != nil {
		t.Fatal(err)
	}
	path := "/v1/stations/enrollments/" + pending.ID + "/pair"
	pollPath := "/v1/stations/enrollments/" + pending.ID + "/poll"
	pollBody := fmt.Sprintf(`{"poll_secret":%q}`, pending.Poll)
	if w := request("POST", pollPath, `{"poll_secret":"wrong"}`, ""); w.Code != http.StatusNotFound {
		t.Fatalf("wrong poll secret status %d", w.Code)
	}
	if w := request("POST", pollPath, pollBody, ""); w.Code != http.StatusOK || !bytes.Contains(w.Body.Bytes(), []byte(`"pending"`)) {
		t.Fatalf("pending poll status %d: %s", w.Code, w.Body.String())
	}
	body := fmt.Sprintf(`{"store_id":%q,"pairing_code":%q}`, first.Store, pending.Code)
	if w := request("POST", path, fmt.Sprintf(`{"store_id":%q,"pairing_code":"invalid"}`, first.Store), first.Token); w.Code != http.StatusNotFound {
		t.Fatalf("wrong pairing code status %d", w.Code)
	}
	if w := request("POST", path, body, other.Token); w.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant pairing status %d", w.Code)
	}
	results := make(chan int, 2)
	for i := 0; i < 2; i++ {
		go func() { results <- request("POST", path, body, first.Token).Code }()
	}
	a, b := <-results, <-results
	if !((a == http.StatusOK && b == http.StatusNotFound) || (b == http.StatusOK && a == http.StatusNotFound)) {
		t.Fatalf("concurrent pairing statuses %d and %d", a, b)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM stations`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("paired station count=%d err=%v", count, err)
	}
	var stationID string
	if err := db.QueryRowContext(ctx, `SELECT id FROM stations`).Scan(&stationID); err != nil {
		t.Fatal(err)
	}
	if w := request("POST", pollPath, pollBody, ""); w.Code != http.StatusOK || !bytes.Contains(w.Body.Bytes(), []byte(stationID)) {
		t.Fatalf("paired poll status %d: %s", w.Code, w.Body.String())
	}
	if _, err := db.ExecContext(ctx, `UPDATE station_enrollments SET expires_at=NOW()-INTERVAL '1 second' WHERE id=$1`, pending.ID); err != nil {
		t.Fatal(err)
	}
	if w := request("POST", pollPath, pollBody, ""); w.Code != http.StatusGone {
		t.Fatalf("expired paired poll status %d", w.Code)
	}
	expiring := request("POST", "/v1/stations/enrollments", fmt.Sprintf(`{"display_name":"Expired station","public_key":%q}`, publicKey), "")
	if expiring.Code != http.StatusCreated {
		t.Fatalf("new enrollment status %d", expiring.Code)
	}
	var expired struct {
		ID   string `json:"enrollment_id"`
		Code string `json:"pairing_code"`
		Poll string `json:"poll_secret"`
	}
	if err := json.Unmarshal(expiring.Body.Bytes(), &expired); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE station_enrollments SET expires_at=NOW()-INTERVAL '1 second' WHERE id=$1`, expired.ID); err != nil {
		t.Fatal(err)
	}
	if w := request("POST", "/v1/stations/enrollments/"+expired.ID+"/pair", fmt.Sprintf(`{"store_id":%q,"pairing_code":%q}`, first.Store, expired.Code), first.Token); w.Code != http.StatusNotFound {
		t.Fatalf("expired pairing status %d", w.Code)
	}
	if w := request("POST", "/v1/stations/enrollments/"+expired.ID+"/poll", fmt.Sprintf(`{"poll_secret":%q}`, expired.Poll), ""); w.Code != http.StatusOK || !bytes.Contains(w.Body.Bytes(), []byte(`"expired"`)) {
		t.Fatalf("expired enrollment poll status %d: %s", w.Code, w.Body.String())
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM stations`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("station count after expiry=%d err=%v", count, err)
	}
	challengeBody := fmt.Sprintf(`{"station_id":%q}`, stationID)
	challenge := request("POST", "/v1/stations/auth/challenge", challengeBody, "")
	if challenge.Code != http.StatusOK {
		t.Fatalf("challenge status %d", challenge.Code)
	}
	var nonce struct {
		Nonce string `json:"nonce"`
	}
	if err := json.Unmarshal(challenge.Body.Bytes(), &nonce); err != nil {
		t.Fatal(err)
	}
	signature := base64.RawStdEncoding.EncodeToString(ed25519.Sign(privateKey, []byte(nonce.Nonce)))
	proof := fmt.Sprintf(`{"station_id":%q,"nonce":%q,"signature":%q}`, stationID, nonce.Nonce, signature)
	badProof := fmt.Sprintf(`{"station_id":%q,"nonce":%q,"signature":%q}`, stationID, nonce.Nonce, base64.RawStdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize)))
	if w := request("POST", "/v1/stations/auth/verify", badProof, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("invalid proof status %d", w.Code)
	}
	verified := request("POST", "/v1/stations/auth/verify", proof, "")
	if verified.Code != http.StatusOK {
		t.Fatalf("verify status %d", verified.Code)
	}
	var stationSession struct {
		Token string `json:"access_token"`
	}
	if err := json.Unmarshal(verified.Body.Bytes(), &stationSession); err != nil {
		t.Fatal(err)
	}
	if w := request("POST", "/v1/stations/auth/verify", proof, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("reused challenge status %d", w.Code)
	}
	if w := request("GET", "/v1/stations/me", "", stationSession.Token); w.Code != http.StatusOK {
		t.Fatalf("active station status %d", w.Code)
	}
	if _, err := db.ExecContext(ctx, `UPDATE station_sessions SET expires_at=NOW()-INTERVAL '1 second' WHERE token_hash=$1`, digest(stationSession.Token)); err != nil {
		t.Fatal(err)
	}
	if w := request("GET", "/v1/stations/me", "", stationSession.Token); w.Code != http.StatusUnauthorized {
		t.Fatalf("expired station status %d", w.Code)
	}
	if _, err := db.ExecContext(ctx, `UPDATE station_sessions SET expires_at=NOW()+INTERVAL '1 hour' WHERE token_hash=$1`, digest(stationSession.Token)); err != nil {
		t.Fatal(err)
	}
	if w := request("POST", "/v1/stations/"+stationID+"/revoke", "", other.Token); w.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant revoke status %d", w.Code)
	}
	if w := request("POST", "/v1/stations/"+stationID+"/revoke", "", first.Token); w.Code != http.StatusOK {
		t.Fatalf("owner revoke status %d", w.Code)
	}
	if w := request("GET", "/v1/stations/me", "", stationSession.Token); w.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session status %d", w.Code)
	}
	if w := request("POST", "/v1/stations/auth/challenge", challengeBody, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("revoked challenge status %d", w.Code)
	}
	if w := request("POST", "/v1/auth/logout", "", first.Token); w.Code != http.StatusOK {
		t.Fatalf("logout status %d", w.Code)
	}
	if w := request("GET", "/v1/auth/me", "", first.Token); w.Code != http.StatusUnauthorized {
		t.Fatalf("logged-out account status %d", w.Code)
	}
	if w := request("POST", "/v1/auth/login", `{"email":"first@example.test","password":"wrong-password"}`, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password status %d", w.Code)
	}
	login := request("POST", "/v1/auth/login", `{"email":"first@example.test","password":"example-password-123"}`, "")
	if login.Code != http.StatusOK {
		t.Fatalf("login status %d", login.Code)
	}
	var loginSession struct {
		Token string `json:"access_token"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &loginSession); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE account_sessions SET expires_at=NOW()-INTERVAL '1 second' WHERE token_hash=$1`, digest(loginSession.Token)); err != nil {
		t.Fatal(err)
	}
	if w := request("GET", "/v1/auth/me", "", loginSession.Token); w.Code != http.StatusUnauthorized {
		t.Fatalf("expired account status %d", w.Code)
	}
	duplicate := request("POST", "/v1/tenants", `{"tenant_name":"Duplicate","store_name":"Duplicate store","owner_email":"second@example.test","owner_password":"example-password-456"}`, "")
	if duplicate.Code != http.StatusConflict {
		t.Fatalf("duplicate provision status %d", duplicate.Code)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM tenants`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("transaction rollback: tenant count=%d err=%v", count, err)
	}
	if w := request("GET", "/readyz", "", ""); w.Code != http.StatusOK {
		t.Fatalf("ready database status %d", w.Code)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if w := request("GET", "/readyz", "", ""); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("closed database readiness status %d", w.Code)
	}
	if w := request("POST", "/v1/auth/login", `{"email":"first@example.test","password":"example-password-123"}`, ""); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("login with unavailable database status %d", w.Code)
	}
	if w := request("GET", "/healthz", "", ""); w.Code != http.StatusOK {
		t.Fatalf("closed database liveness status %d", w.Code)
	}
}
