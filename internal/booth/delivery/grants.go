package delivery

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	DefaultGrantTTL      = 15 * time.Minute
	MaxGrantTTL          = 24 * time.Hour
	DefaultDownloadLimit = 3
	MaxDownloadLimit     = 20
	maxGrantStoreBytes   = 16 << 20
)

var ErrGrantUnavailable = errors.New("delivery grant is unavailable")

type Grant struct {
	ID             string
	SessionID      string
	ArtifactID     string
	ArtifactSHA256 string
	ByteSize       int64
	TokenDigest    string
	CreatedAt      time.Time
	ExpiresAt      time.Time
	RevokedAt      time.Time
	Downloads      int
	MaxDownloads   int `json:",omitempty"`
}

type grantFile struct {
	Version int
	Grants  []Grant
}

// GrantStore persists only token digests. Artifact paths and bearer tokens are
// deliberately absent from the durable record.
type GrantStore struct {
	mu     sync.Mutex
	path   string
	grants map[string]Grant
}

func OpenGrantStore(path string) (*GrantStore, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errors.New("grant store path is required")
	}
	store := &GrantStore{path: path, grants: make(map[string]Grant)}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return store, nil
	}
	if err != nil {
		return nil, fmt.Errorf("inspect delivery grant store: %w", err)
	}
	if !info.Mode().IsRegular() || info.Size() > maxGrantStoreBytes {
		return nil, errors.New("delivery grant store is not a bounded regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open delivery grant store: %w", err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxGrantStoreBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read delivery grant store: %w", err)
	}
	if len(data) > maxGrantStoreBytes {
		return nil, errors.New("delivery grant store exceeds its size limit")
	}
	var file grantFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("decode delivery grant store: %w", err)
	}
	if file.Version != 1 {
		return nil, fmt.Errorf("unsupported delivery grant store version %d", file.Version)
	}
	for _, grant := range file.Grants {
		if !validGrantRecord(grant) {
			return nil, errors.New("delivery grant store contains an invalid record")
		}
		if _, exists := store.grants[grant.ID]; exists {
			return nil, errors.New("delivery grant store contains duplicate IDs")
		}
		store.grants[grant.ID] = grant
	}
	return store, nil
}

func (s *GrantStore) Create(sessionID, artifactID, sourcePath string, ttl time.Duration, now time.Time) (Grant, string, error) {
	return s.CreateWithLimit(sessionID, artifactID, sourcePath, ttl, DefaultDownloadLimit, now)
}

func (s *GrantStore) CreateWithLimit(sessionID, artifactID, sourcePath string, ttl time.Duration, limit int, now time.Time) (Grant, string, error) {
	if s == nil {
		return Grant{}, "", errors.New("delivery grant store is required")
	}
	if !validOpaqueID(sessionID) || !validOpaqueID(artifactID) {
		return Grant{}, "", errors.New("session and artifact IDs must be valid opaque identifiers")
	}
	if ttl <= 0 {
		ttl = DefaultGrantTTL
	}
	if ttl > MaxGrantTTL {
		return Grant{}, "", errors.New("delivery grant lifetime exceeds 24 hours")
	}
	if limit < 1 || limit > MaxDownloadLimit {
		return Grant{}, "", errors.New("delivery download limit must be between 1 and 20")
	}
	digest, size, err := digestArtifact(sourcePath)
	if err != nil {
		return Grant{}, "", err
	}
	tokenBytes := make([]byte, 32)
	idBytes := make([]byte, 16)
	if _, err := rand.Read(tokenBytes); err != nil {
		return Grant{}, "", fmt.Errorf("generate delivery token: %w", err)
	}
	if _, err := rand.Read(idBytes); err != nil {
		return Grant{}, "", fmt.Errorf("generate delivery grant ID: %w", err)
	}
	token := hex.EncodeToString(tokenBytes)
	tokenHash := sha256.Sum256([]byte(token))
	grant := Grant{
		ID: hex.EncodeToString(idBytes), SessionID: sessionID, ArtifactID: artifactID,
		ArtifactSHA256: digest, ByteSize: size, TokenDigest: hex.EncodeToString(tokenHash[:]),
		CreatedAt: now.UTC(), ExpiresAt: now.UTC().Add(ttl),
		MaxDownloads: limit,
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, existing := range s.grants {
		if !now.Before(existing.ExpiresAt) {
			delete(s.grants, id)
		}
	}
	s.grants[grant.ID] = grant
	if err := s.persistLocked(); err != nil {
		delete(s.grants, grant.ID)
		return Grant{}, "", err
	}
	return grant, token, nil
}

func (s *GrantStore) Resolve(token string, now time.Time) (Grant, error) {
	if s == nil || len(token) != 64 {
		return Grant{}, ErrGrantUnavailable
	}
	sum := sha256.Sum256([]byte(token))
	candidate := hex.EncodeToString(sum[:])
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, grant := range s.grants {
		if subtle.ConstantTimeCompare([]byte(candidate), []byte(grant.TokenDigest)) != 1 {
			continue
		}
		limit := grant.MaxDownloads
		if limit == 0 {
			limit = DefaultDownloadLimit
		} // Existing version-1 records.
		if !grant.RevokedAt.IsZero() || !now.Before(grant.ExpiresAt) || grant.Downloads >= limit {
			return Grant{}, ErrGrantUnavailable
		}
		grant.Downloads++
		s.grants[grant.ID] = grant
		if err := s.persistLocked(); err != nil {
			grant.Downloads--
			s.grants[grant.ID] = grant
			return Grant{}, ErrGrantUnavailable
		}
		return grant, nil
	}
	return Grant{}, ErrGrantUnavailable
}

func (s *GrantStore) Revoke(id string, now time.Time) error {
	if s == nil || !validOpaqueID(id) {
		return ErrGrantUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	grant, ok := s.grants[id]
	if !ok || !grant.RevokedAt.IsZero() {
		return ErrGrantUnavailable
	}
	grant.RevokedAt = now.UTC()
	s.grants[id] = grant
	if err := s.persistLocked(); err != nil {
		grant.RevokedAt = time.Time{}
		s.grants[id] = grant
		return err
	}
	return nil
}

func (s *GrantStore) persistLocked() error {
	grants := make([]Grant, 0, len(s.grants))
	for _, grant := range s.grants {
		grants = append(grants, grant)
	}
	data, err := json.MarshalIndent(grantFile{Version: 1, Grants: grants}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode delivery grant store: %w", err)
	}
	if len(data) > maxGrantStoreBytes {
		return errors.New("delivery grant store exceeds its size limit")
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return fmt.Errorf("prepare delivery grant directory: %w", err)
	}
	temp, err := os.CreateTemp(filepath.Dir(s.path), ".delivery-grants-*.tmp")
	if err != nil {
		return fmt.Errorf("create delivery grant temporary file: %w", err)
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if err := temp.Chmod(0o600); err != nil {
		temp.Close()
		return err
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tempPath, s.path); err != nil {
		return fmt.Errorf("publish delivery grant store: %w", err)
	}
	return nil
}

func digestArtifact(path string) (string, int64, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", 0, fmt.Errorf("inspect finalized artifact: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Size() < 1 {
		return "", 0, errors.New("finalized artifact must be a non-empty regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return "", 0, fmt.Errorf("open finalized artifact: %w", err)
	}
	defer file.Close()
	if config, err := jpeg.DecodeConfig(file); err != nil || config.Width < 1 || config.Height < 1 {
		return "", 0, errors.New("finalized artifact is not a valid JPEG image")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", 0, fmt.Errorf("rewind finalized artifact: %w", err)
	}
	hash := sha256.New()
	size, err := io.Copy(hash, file)
	if err != nil {
		return "", 0, fmt.Errorf("hash finalized artifact: %w", err)
	}
	return hex.EncodeToString(hash.Sum(nil)), size, nil
}

func validOpaqueID(value string) bool {
	if len(value) < 8 || len(value) > 128 || strings.TrimSpace(value) != value {
		return false
	}
	for _, r := range value {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

func validGrantRecord(grant Grant) bool {
	limit := grant.MaxDownloads
	if limit == 0 {
		limit = DefaultDownloadLimit
	}
	if !validOpaqueID(grant.ID) || !validOpaqueID(grant.SessionID) || !validOpaqueID(grant.ArtifactID) ||
		len(grant.ArtifactSHA256) != 64 || len(grant.TokenDigest) != 64 || grant.ByteSize < 1 ||
		grant.CreatedAt.IsZero() || !grant.ExpiresAt.After(grant.CreatedAt) || limit < 1 || limit > MaxDownloadLimit || grant.Downloads < 0 || grant.Downloads > limit {
		return false
	}
	_, digestErr := hex.DecodeString(grant.ArtifactSHA256)
	_, tokenErr := hex.DecodeString(grant.TokenDigest)
	return digestErr == nil && tokenErr == nil
}
