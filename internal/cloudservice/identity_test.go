package cloudservice

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPasswordHashRoundTrip(t *testing.T) {
	encoded, err := hashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !verifyPassword("correct horse battery staple", encoded) {
		t.Fatal("password should verify")
	}
	if verifyPassword("incorrect password", encoded) {
		t.Fatal("incorrect password verified")
	}
	if verifyPassword("anything", []byte("invalid")) {
		t.Fatal("malformed hash verified")
	}
}

func TestPasswordPolicy(t *testing.T) {
	if _, err := hashPassword("short"); err == nil {
		t.Fatal("short password accepted")
	}
	if _, err := hashPassword(strings.Repeat("x", 1025)); err == nil {
		t.Fatal("oversized password accepted")
	}
}

func TestRandomTokensAreHighEntropyAndURLSafe(t *testing.T) {
	token, err := randomToken()
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		t.Fatal(err)
	}
	if len(decoded) != 32 {
		t.Fatalf("token entropy = %d bytes", len(decoded))
	}
	if strings.ContainsAny(token, "+/=") {
		t.Fatal("token is not URL safe")
	}
}

func TestEd25519StationProof(t *testing.T) {
	pub, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	nonce := "fresh-single-use-challenge"
	signature := ed25519.Sign(private, []byte(nonce))
	if !ed25519.Verify(pub, []byte(nonce), signature) {
		t.Fatal("valid proof rejected")
	}
	if ed25519.Verify(pub, []byte("different"), signature) {
		t.Fatal("proof accepted for different nonce")
	}
	encoded := base64.RawStdEncoding.EncodeToString(pub)
	parsed, err := parsePublicKey(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !subtleCompare(parsed, pub) {
		t.Fatal("public key changed during parsing")
	}
}

func TestEnrollmentCodeAndPollSecretDigestAreDifferent(t *testing.T) {
	code, err := randomToken()
	if err != nil {
		t.Fatal(err)
	}
	poll, err := randomToken()
	if err != nil {
		t.Fatal(err)
	}
	if subtleCompare(digest(code), digest(poll)) {
		t.Fatal("independent secrets unexpectedly match")
	}
}

func TestProcessLimiterEnforcesWindow(t *testing.T) {
	limiter := newProcessLimiter()
	if !limiter.allow("ip", 2, time.Minute) || !limiter.allow("ip", 2, time.Minute) {
		t.Fatal("request unexpectedly denied")
	}
	if limiter.allow("ip", 2, time.Minute) {
		t.Fatal("request limit not enforced")
	}
}

func TestSetupDisabledWithoutConfiguredToken(t *testing.T) {
	h := NewHandlerWithSetupToken(nil, nil, "")
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/v1/setup", strings.NewReader(`{}`))
	h.ServeHTTP(rec, req)
	if rec.Code != 404 {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestBearerParsing(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer token-value")
	if got := bearer(req); got != "token-value" {
		t.Fatalf("got %q", got)
	}
	req.Header.Set("Authorization", "Basic token-value")
	if got := bearer(req); got != "" {
		t.Fatalf("unexpected token %q", got)
	}
}

func TestDecodeJSONRejectsTrailingData(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/v1/setup", strings.NewReader(`{} {}`))
	if decodeJSON(rec, req, &struct{}{}) {
		t.Fatal("trailing JSON accepted")
	}
	if rec.Code != 400 {
		t.Fatalf("status = %d", rec.Code)
	}
}
