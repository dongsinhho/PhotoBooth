package delivery

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

type LANServiceOptions struct {
	Scope          FirewallConfig
	Firewall       LANFirewall
	GrantStorePath string
	Resolve        ArtifactResolver
	DownloadLimit  int
}

// LANFirewall manages the dedicated rule for the exact listener scope.
// Remove must tolerate an absent rule and recover from a partial Apply.
type LANFirewall interface {
	Apply(FirewallConfig) error
	Remove(FirewallConfig) error
}

type GuestDelivery struct {
	GrantID   string    `json:"grant_id"`
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
}

type cachedDelivery struct {
	delivery GuestDelivery
}

type LANService struct {
	mu                 sync.Mutex
	store              *GrantStore
	handler            *HTTPHandler
	listener           net.Listener
	server             *http.Server
	serveErr           error
	scope              FirewallConfig
	firewall           LANFirewall
	lease              io.Closer
	acquireLease       func() (io.Closer, error)
	downloadLimit      int
	rulePendingCleanup bool
	bind               func(net.IP, int, http.Handler) (net.Listener, *http.Server, error)
	links              map[string]cachedDelivery
}

func NewLANService(options LANServiceOptions) (*LANService, error) {
	if err := validateFirewallConfig(options.Scope); err != nil {
		return nil, err
	}
	if options.Firewall == nil {
		return nil, errors.New("LAN delivery requires a scoped firewall")
	}
	if options.GrantStorePath == "" || options.Resolve == nil {
		return nil, errors.New("LAN delivery grant store and artifact resolver are required")
	}
	if options.DownloadLimit == 0 {
		options.DownloadLimit = DefaultDownloadLimit
	}
	if options.DownloadLimit < 1 || options.DownloadLimit > MaxDownloadLimit {
		return nil, errors.New("delivery download limit must be between 1 and 20")
	}
	store, err := OpenGrantStore(options.GrantStorePath)
	if err != nil {
		return nil, err
	}
	handler, err := NewHTTPHandler(store, options.Resolve)
	if err != nil {
		return nil, err
	}
	scope := options.Scope
	scope.Address = append(net.IP(nil), scope.Address.To4()...)
	scope.ClientNetwork = &net.IPNet{
		IP:   append(net.IP(nil), scope.ClientNetwork.IP.To4()...),
		Mask: append(net.IPMask(nil), scope.ClientNetwork.Mask...),
	}
	if err := handler.SetAllowedClientNetwork(scope.ClientNetwork); err != nil {
		return nil, err
	}
	return &LANService{
		store: store, handler: handler, scope: scope, firewall: options.Firewall,
		bind: NewLANListener, acquireLease: acquireLANLease, downloadLimit: options.DownloadLimit, links: make(map[string]cachedDelivery),
	}, nil
}

// Start applies the scoped firewall before binding. A failed bind rolls back
// the rule. A failed rollback must be cleaned up by Stop before another start.
func (s *LANService) Start() error {
	if s == nil {
		return errors.New("LAN delivery service is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.server != nil {
		return s.serveErr
	}
	if s.rulePendingCleanup {
		return errors.New("LAN firewall cleanup is pending; stop LAN delivery before restarting")
	}
	lease, err := s.acquireLease()
	if err != nil {
		return fmt.Errorf("coordinate LAN delivery: %w", err)
	}
	s.lease = lease
	s.rulePendingCleanup = true
	apply := s.firewall.Apply
	if coordinated, ok := s.firewall.(interface{ applyCoordinated(FirewallConfig) error }); ok {
		apply = coordinated.applyCoordinated
	}
	if err := apply(s.scope); err != nil {
		if errors.Is(err, errFirewallUnchanged) {
			s.rulePendingCleanup = false
			return errors.Join(err, s.releaseLease())
		}
		return errors.Join(fmt.Errorf("apply LAN firewall rule: %w", err), s.removeFirewallRule())
	}
	listener, server, err := s.bind(s.scope.Address, s.scope.Port, s.handler)
	if err != nil {
		return errors.Join(err, s.removeFirewallRule())
	}
	s.listener, s.server, s.serveErr = listener, server, nil
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.mu.Lock()
			if s.server == server {
				s.serveErr = err
			}
			s.mu.Unlock()
		}
	}()
	return nil
}

func (s *LANService) Stop(ctx context.Context) error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	server := s.server
	listener := s.listener
	s.server = nil
	s.listener = nil
	s.serveErr = nil
	s.links = make(map[string]cachedDelivery)
	var stopErr error
	if server != nil {
		if ctx == nil {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
		}
		// Close the socket even if the Serve goroutine has yet to register it.
		if err := listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			stopErr = fmt.Errorf("close LAN delivery listener: %w", err)
		}
		if err := server.Shutdown(ctx); err != nil {
			if !errors.Is(err, net.ErrClosed) {
				stopErr = errors.Join(stopErr, fmt.Errorf("stop LAN delivery server: %w", errors.Join(err, server.Close())))
			}
		}
	}
	return errors.Join(stopErr, s.removeFirewallRule())
}

func (s *LANService) removeFirewallRule() error {
	if s.rulePendingCleanup {
		if err := s.firewall.Remove(s.scope); err != nil {
			return fmt.Errorf("remove LAN firewall rule: %w", err)
		}
		s.rulePendingCleanup = false
	}
	return s.releaseLease()
}

func (s *LANService) releaseLease() error {
	if s.lease == nil {
		return nil
	}
	lease := s.lease
	s.lease = nil
	return lease.Close()
}

func (s *LANService) Status() (running, cleanupRequired bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	running = s.server != nil && s.serveErr == nil
	return running, !running && s.rulePendingCleanup
}

// CreateGrant is called only by trusted application code after local save has
// succeeded. Repeated UI refreshes return the same in-memory link instead of
// creating additional bearer tokens. After process restart, a new explicit
// delivery attempt creates a new token; raw tokens are never persisted.
func (s *LANService) CreateGrant(sessionID, artifactID string, ttl time.Duration, now time.Time) (GuestDelivery, error) {
	if s == nil {
		return GuestDelivery{}, errors.New("LAN delivery service is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.server == nil || s.listener == nil || s.serveErr != nil {
		return GuestDelivery{}, errors.New("LAN delivery is not running")
	}
	artifactPath, err := s.handler.Resolve(sessionID, artifactID)
	if err != nil {
		return GuestDelivery{}, err
	}
	key := sessionID + "/" + artifactID
	if existing, ok := s.links[key]; ok {
		if !now.Before(existing.delivery.ExpiresAt) {
			return GuestDelivery{}, ErrGrantUnavailable
		}
		return existing.delivery, nil
	}
	if err := session.ValidateJPEGFile(artifactPath); err != nil {
		return GuestDelivery{}, fmt.Errorf("validate finalized JPEG: %w", err)
	}
	grant, token, err := s.store.CreateWithLimit(sessionID, artifactID, artifactPath, ttl, s.downloadLimit, now)
	if err != nil {
		return GuestDelivery{}, err
	}
	link := url.URL{
		Scheme: "http",
		Host:   net.JoinHostPort(s.scope.Address.String(), strconv.Itoa(s.scope.Port)),
		Path:   "/d/" + token,
	}
	delivery := GuestDelivery{GrantID: grant.ID, URL: link.String(), ExpiresAt: grant.ExpiresAt}
	for key, cached := range s.links {
		if !now.Before(cached.delivery.ExpiresAt) {
			delete(s.links, key)
		}
	}
	s.links[key] = cachedDelivery{delivery: delivery}
	return delivery, nil
}

func (s *LANService) Revoke(grantID string, now time.Time) error {
	if s == nil {
		return ErrGrantUnavailable
	}
	if err := s.store.Revoke(grantID, now); err != nil {
		return err
	}
	s.mu.Lock()
	for key, cached := range s.links {
		if cached.delivery.GrantID == grantID {
			delete(s.links, key)
		}
	}
	s.mu.Unlock()
	return nil
}
