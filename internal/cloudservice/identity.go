package cloudservice

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"
)

const (
	accountSessionTTL = 12 * time.Hour
	stationSessionTTL = 15 * time.Minute
	enrollmentTTL     = 10 * time.Minute
	challengeTTL      = 2 * time.Minute
)

func randomBytes(n int) ([]byte, error) {
	b := make([]byte, n)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return nil, err
	}
	return b, nil
}
func randomID() (string, error) {
	b, err := randomBytes(16)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
func randomToken() (string, error) {
	b, err := randomBytes(32)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
func digest(value string) []byte { sum := sha256.Sum256([]byte(value)); return sum[:] }
func hashPassword(password string) ([]byte, error) {
	if len(password) < 12 || len(password) > 1024 {
		return nil, errors.New("password must be between 12 and 1024 bytes")
	}
	salt, err := randomBytes(16)
	if err != nil {
		return nil, err
	}
	derived := argon2.IDKey([]byte(password), salt, 2, 64*1024, 2, 32)
	return append(append([]byte{1}, salt...), derived...), nil
}
func verifyPassword(password string, encoded []byte) bool {
	if len(encoded) != 49 || encoded[0] != 1 {
		return false
	}
	candidate := argon2.IDKey([]byte(password), encoded[1:17], 2, 64*1024, 2, 32)
	return subtleCompare(candidate, encoded[17:])
}
func subtleCompare(a, b []byte) bool { return subtle.ConstantTimeCompare(a, b) == 1 }

func validEmail(email string) bool {
	email = strings.TrimSpace(email)
	if len(email) < 3 || len(email) > 254 || strings.ContainsAny(email, " \t\r\n") {
		return false
	}
	at := strings.LastIndexByte(email, '@')
	return at > 0 && at < len(email)-3 && strings.Contains(email[at+1:], ".")
}
func validName(name string) bool { return len(strings.TrimSpace(name)) >= 2 && len(name) <= 120 }
func bearer(r *http.Request) string {
	value := r.Header.Get("Authorization")
	if len(value) < 8 || !strings.EqualFold(value[:7], "Bearer ") {
		return ""
	}
	return strings.TrimSpace(value[7:])
}
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

// processLimiter is a conservative per-process abuse guard. Production deployments
// should additionally rate-limit at the reverse proxy and persist account lockouts.
type processLimiter struct {
	mu   sync.Mutex
	hits map[string][]time.Time
}

func newProcessLimiter() *processLimiter { return &processLimiter{hits: make(map[string][]time.Time)} }
func (l *processLimiter) allow(key string, limit int, window time.Duration) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	recent := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if now.Sub(t) < window {
			recent = append(recent, t)
		}
	}
	if len(recent) >= limit {
		l.hits[key] = recent
		return false
	}
	l.hits[key] = append(recent, now)
	if len(l.hits) > 10000 {
		for k, v := range l.hits {
			if len(v) == 0 || now.Sub(v[len(v)-1]) > window {
				delete(l.hits, k)
			}
		}
	}
	return true
}

func parsePublicKey(encoded string) (ed25519.PublicKey, error) {
	b, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil || len(b) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("public_key must be base64-encoded Ed25519 public key")
	}
	return ed25519.PublicKey(b), nil
}
