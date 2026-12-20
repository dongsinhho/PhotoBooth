package delivery

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/lan"
)

type ArtifactResolver func(sessionID, artifactID string) (string, error)

type clientWindow struct {
	started time.Time
	count   int
}

type HTTPHandler struct {
	Store          *GrantStore
	Resolve        ArtifactResolver
	Now            func() time.Time
	slots          chan struct{}
	clientMu       sync.Mutex
	clients        map[string]clientWindow
	allowedNetwork *net.IPNet
}

const (
	clientRateWindow  = time.Minute
	clientRateLimit   = 30
	maxTrackedClients = 1024
)

func NewHTTPHandler(store *GrantStore, resolve ArtifactResolver) (*HTTPHandler, error) {
	if store == nil || resolve == nil {
		return nil, errors.New("delivery grant store and artifact resolver are required")
	}
	return &HTTPHandler{Store: store, Resolve: resolve, Now: time.Now, slots: make(chan struct{}, 4), clients: make(map[string]clientWindow)}, nil
}

func (h *HTTPHandler) SetAllowedClientNetwork(network *net.IPNet) error {
	if h == nil || !lan.IsPrivateSubnet(network) {
		return errors.New("delivery requires an explicit private client network")
	}
	h.allowedNetwork = &net.IPNet{IP: append(net.IP(nil), network.IP...), Mask: append(net.IPMask(nil), network.Mask...)}
	return nil
}

func (h *HTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.Method != http.MethodGet || r.URL.RawQuery != "" || !strings.HasPrefix(r.URL.Path, "/d/") {
		http.NotFound(w, r)
		return
	}
	token := strings.TrimPrefix(r.URL.Path, "/d/")
	if len(token) != 64 || strings.Contains(token, "/") {
		http.NotFound(w, r)
		return
	}
	if _, err := hex.DecodeString(token); err != nil || strings.ToLower(token) != token {
		http.NotFound(w, r)
		return
	}
	select {
	case h.slots <- struct{}{}:
		defer func() { <-h.slots }()
	default:
		http.Error(w, "Temporarily unavailable", http.StatusServiceUnavailable)
		return
	}
	now := time.Now()
	if h.Now != nil {
		now = h.Now()
	}
	if !h.clientAllowed(r.RemoteAddr) {
		http.NotFound(w, r)
		return
	}
	if !h.allowClient(r.RemoteAddr, now) {
		http.Error(w, "Too many requests", http.StatusTooManyRequests)
		return
	}
	grant, err := h.Store.Resolve(token, now)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	path, err := h.Resolve(grant.SessionID, grant.ArtifactID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	file, err := os.Open(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() != grant.ByteSize {
		http.NotFound(w, r)
		return
	}
	hash := sha256.New()
	size, err := io.Copy(hash, file)
	if err != nil || size != grant.ByteSize || subtle.ConstantTimeCompare([]byte(hex.EncodeToString(hash.Sum(nil))), []byte(grant.ArtifactSHA256)) != 1 {
		http.NotFound(w, r)
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Content-Disposition", "attachment; filename=\"photobooth.jpg\"")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", grant.ByteSize))
	w.WriteHeader(http.StatusOK)
	_, _ = io.CopyN(w, file, grant.ByteSize)
}

func (h *HTTPHandler) allowClient(remoteAddr string, now time.Time) bool {
	client := remoteAddr
	if host, _, err := net.SplitHostPort(remoteAddr); err == nil {
		client = host
	}
	if client == "" {
		client = "unknown"
	}

	h.clientMu.Lock()
	defer h.clientMu.Unlock()
	window, ok := h.clients[client]
	if !ok {
		if len(h.clients) >= maxTrackedClients {
			for key, candidate := range h.clients {
				if now.Sub(candidate.started) >= clientRateWindow {
					delete(h.clients, key)
				}
			}
			if len(h.clients) >= maxTrackedClients {
				return false
			}
		}
		window = clientWindow{started: now, count: 0}
	}
	if now.Sub(window.started) >= clientRateWindow || now.Before(window.started) {
		window = clientWindow{started: now, count: 0}
	}
	if window.count >= clientRateLimit {
		h.clients[client] = window
		return false
	}
	window.count++
	h.clients[client] = window
	return true
}

func (h *HTTPHandler) clientAllowed(remoteAddr string) bool {
	if h == nil || h.allowedNetwork == nil {
		return false
	}
	client := remoteAddr
	if host, _, err := net.SplitHostPort(remoteAddr); err == nil {
		client = host
	}
	ip := net.ParseIP(client)
	return ip != nil && h.allowedNetwork.Contains(ip)
}
