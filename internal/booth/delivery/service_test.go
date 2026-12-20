package delivery

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type lifecycleFirewall struct {
	events    []string
	applyErr  error
	removeErr error
	onRemove  func()
}

func (f *lifecycleFirewall) Apply(FirewallConfig) error {
	f.events = append(f.events, "apply")
	return f.applyErr
}

func (f *lifecycleFirewall) Remove(FirewallConfig) error {
	f.events = append(f.events, "remove")
	if f.onRemove != nil {
		f.onRemove()
	}
	return f.removeErr
}

type lifecycleListener struct {
	closed chan struct{}
	once   sync.Once
}

func (l *lifecycleListener) Addr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(192, 168, 1, 11), Port: 8765}
}

func (l *lifecycleListener) Accept() (net.Conn, error) {
	<-l.closed
	return nil, net.ErrClosed
}

func (l *lifecycleListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return nil
}

func TestLANServiceFirewallBeforeBindAndRollback(t *testing.T) {
	denied := errors.New("firewall access denied")
	bindFailed := errors.New("could not bind")
	cleanupFailed := errors.New("could not remove rule")
	firewall := &lifecycleFirewall{applyErr: denied}
	service, err := NewLANService(LANServiceOptions{
		Scope: testFirewallConfig(), Firewall: firewall,
		GrantStorePath: filepath.Join(t.TempDir(), "grants.json"),
		Resolve:        func(string, string) (string, error) { return "", errors.New("no output") },
	})
	if err != nil {
		t.Fatal(err)
	}
	service.bind = func(address net.IP, port int, _ http.Handler) (net.Listener, *http.Server, error) {
		firewall.events = append(firewall.events, "bind")
		if !address.Equal(service.scope.Address) || port != service.scope.Port {
			t.Fatal("listener differs from firewall scope")
		}
		return nil, nil, bindFailed
	}
	if err := service.Start(); !errors.Is(err, denied) {
		t.Fatalf("start with denied firewall = %v", err)
	}
	firewall.applyErr = nil
	firewall.removeErr = cleanupFailed
	if err := service.Start(); !errors.Is(err, bindFailed) || !errors.Is(err, cleanupFailed) {
		t.Fatalf("start with failed bind and rollback = %v", err)
	}
	if err := service.Start(); err == nil {
		t.Fatal("start succeeded with firewall cleanup pending")
	}
	firewall.removeErr = nil
	if err := service.Stop(nil); err != nil {
		t.Fatal(err)
	}
	if err := service.Stop(nil); err != nil {
		t.Fatal(err)
	}
	if err := service.Start(); !errors.Is(err, bindFailed) || errors.Is(err, cleanupFailed) {
		t.Fatalf("start after cleanup = %v", err)
	}
	want := []string{"apply", "remove", "apply", "bind", "remove", "remove", "apply", "bind", "remove"}
	if !reflect.DeepEqual(firewall.events, want) {
		t.Fatalf("events = %v, want %v", firewall.events, want)
	}
}

func TestLANServiceStopClosesListenerBeforeRemovingRule(t *testing.T) {
	listener := &lifecycleListener{closed: make(chan struct{})}
	firewall := &lifecycleFirewall{onRemove: func() {
		select {
		case <-listener.closed:
		default:
			t.Error("firewall was removed before closing the listener")
		}
	}}
	service, err := NewLANService(LANServiceOptions{
		Scope: testFirewallConfig(), Firewall: firewall,
		GrantStorePath: filepath.Join(t.TempDir(), "grants.json"),
		Resolve:        func(string, string) (string, error) { return "", errors.New("no output") },
	})
	if err != nil {
		t.Fatal(err)
	}
	service.bind = func(_ net.IP, _ int, handler http.Handler) (net.Listener, *http.Server, error) {
		firewall.events = append(firewall.events, "bind")
		return listener, &http.Server{Handler: handler}, nil
	}
	if err := service.Start(); err != nil {
		t.Fatal(err)
	}
	if err := service.Start(); err != nil {
		t.Fatal(err)
	}
	if err := service.Stop(nil); err != nil {
		t.Fatal(err)
	}
	want := []string{"apply", "bind", "remove"}
	if !reflect.DeepEqual(firewall.events, want) {
		t.Fatalf("events = %v, want %v", firewall.events, want)
	}
}

func TestLANServicePreflightDenialLeavesNoCleanupPending(t *testing.T) {
	runner := &recordingRunner{err: errors.New("permission denied")}
	service, err := NewLANService(LANServiceOptions{
		Scope:          testFirewallConfig(),
		Firewall:       &FirewallManager{OS: "linux", Runner: runner, ruleID: "PhotoBooth-LAN-Delivery-AAAAAAAAAAAAAAAAAAAAAAAAAA"},
		GrantStorePath: filepath.Join(t.TempDir(), "grants.json"),
		Resolve:        func(string, string) (string, error) { return "", ErrGrantUnavailable },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Start(); !errors.Is(err, errFirewallUnchanged) {
		t.Fatalf("start with denied firewall inspection: %v", err)
	}
	if running, cleanup := service.Status(); running || cleanup {
		t.Fatalf("preflight denial left running=%t cleanup=%t", running, cleanup)
	}
	if err := service.Stop(nil); err != nil || len(runner.commands) != 1 {
		t.Fatalf("stop after preflight denial: err=%v, commands=%v", err, runner.commands)
	}
}

func TestLANServiceLeaseHeldUntilFirewallCleanup(t *testing.T) {
	cleanupErr := errors.New("firewall cleanup failed")
	firewall := &lifecycleFirewall{removeErr: cleanupErr}
	service, err := NewLANService(LANServiceOptions{Scope: testFirewallConfig(), Firewall: firewall,
		GrantStorePath: filepath.Join(t.TempDir(), "grants.json"), Resolve: func(string, string) (string, error) { return "", ErrGrantUnavailable }})
	if err != nil {
		t.Fatal(err)
	}
	service.bind = func(net.IP, int, http.Handler) (net.Listener, *http.Server, error) {
		return nil, nil, errors.New("bind failed")
	}
	if err := service.Start(); !errors.Is(err, cleanupErr) {
		t.Fatalf("cleanup failure: %v", err)
	}
	if lease, err := acquireLANLease(); err == nil {
		_ = lease.Close()
		t.Fatal("lease released before firewall cleanup")
	}
	firewall.removeErr = nil
	if err := service.Stop(nil); err != nil {
		t.Fatal(err)
	}
	lease, err := acquireLANLease()
	if err != nil {
		t.Fatalf("lease not released after cleanup: %v", err)
	}
	if err := lease.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestLANServiceLinksServeOnlyTheirJPEGAndExpire(t *testing.T) {
	const firstID, secondID = "session-first", "session-second"
	root := t.TempDir()
	paths := map[string]string{firstID: filepath.Join(root, "first.jpg"), secondID: filepath.Join(root, "second.jpg")}
	first := testJPEG(t)
	otherImage := image.NewRGBA(image.Rect(0, 0, 8, 8))
	otherImage.Set(0, 0, color.White)
	var otherBuffer bytes.Buffer
	if err := jpeg.Encode(&otherBuffer, otherImage, nil); err != nil {
		t.Fatal(err)
	}
	second := otherBuffer.Bytes()
	for id, payload := range map[string][]byte{firstID: first, secondID: second} {
		if err := os.WriteFile(paths[id], payload, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	service, err := NewLANService(LANServiceOptions{
		Scope: testFirewallConfig(), Firewall: &lifecycleFirewall{}, GrantStorePath: filepath.Join(root, "grants.json"),
		Resolve: func(id, artifact string) (string, error) {
			if artifact != "final-photo" || paths[id] == "" {
				return "", ErrGrantUnavailable
			}
			return paths[id], nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	var clock atomic.Int64
	clock.Store(start.UnixNano())
	service.handler.Now = func() time.Time { return time.Unix(0, clock.Load()) }
	service.bind = func(_ net.IP, _ int, handler http.Handler) (net.Listener, *http.Server, error) {
		listener, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			return nil, nil, err
		}
		// Keep the test socket on loopback and simulate an authorized source
		// only inside this harness. The normal handler still enforces the CIDR.
		return listener, &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.RemoteAddr = "192.168.1.24:43210"
			handler.ServeHTTP(w, r)
		})}, nil
	}
	if _, err := service.CreateGrant(firstID, "final-photo", DefaultGrantTTL, start); err == nil {
		t.Fatal("issued a link before the listener started")
	}
	if err := service.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := service.Stop(nil); err != nil {
			t.Error(err)
		}
	})
	firstGrant, err := service.CreateGrant(firstID, "final-photo", DefaultGrantTTL, start)
	if err != nil {
		t.Fatal(err)
	}
	same, err := service.CreateGrant(firstID, "final-photo", DefaultGrantTTL, start)
	if err != nil || same != firstGrant {
		t.Fatal("refresh changed the grant")
	}
	secondGrant, err := service.CreateGrant(secondID, "final-photo", DefaultGrantTTL, start)
	if err != nil || secondGrant.URL == firstGrant.URL {
		t.Fatalf("second session did not get a distinct URL: %v", err)
	}
	addr := service.listener.Addr().String()
	transport := &http.Transport{DisableKeepAlives: true}
	client := &http.Client{Transport: transport, Timeout: 3 * time.Second}
	request := func(rawURL string, at time.Time) (int, []byte) {
		t.Helper()
		clock.Store(at.UnixNano())
		target, err := url.Parse(rawURL)
		if err != nil {
			t.Fatal("invalid grant URL")
		}
		target.Host = addr
		response, err := client.Get(target.String())
		if err != nil {
			t.Fatal("could not connect to loopback test listener")
		}
		defer response.Body.Close()
		data, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		return response.StatusCode, data
	}
	for _, tc := range []struct {
		grant   GuestDelivery
		payload []byte
	}{{firstGrant, first}, {secondGrant, second}} {
		code, data := request(tc.grant.URL, start)
		if code != http.StatusOK || !bytes.Equal(data, tc.payload) {
			t.Fatalf("grant did not return its own JPEG: HTTP %d", code)
		}
	}
	for range 2 {
		if code, data := request(secondGrant.URL, start); code != http.StatusOK || !bytes.Equal(data, second) {
			t.Fatalf("download before the quota returned HTTP %d", code)
		}
	}
	if code, _ := request(secondGrant.URL, start); code != http.StatusNotFound {
		t.Fatalf("fourth request returned HTTP %d", code)
	}
	if code, _ := request(firstGrant.URL, firstGrant.ExpiresAt); code != http.StatusNotFound {
		t.Fatalf("expired grant returned HTTP %d", code)
	}
	if _, err := service.CreateGrant(firstID, "final-photo", DefaultGrantTTL, firstGrant.ExpiresAt); !errors.Is(err, ErrGrantUnavailable) {
		t.Fatalf("current expired link was reissued: %v", err)
	}
}
