package delivery

import (
	"net"
	"net/http"
	"testing"
)

func TestNewLANListenerRejectsUnsafeBindAddresses(t *testing.T) {
	for _, address := range []string{"0.0.0.0", "127.0.0.1", "::", "::1", "fd00::1", "8.8.8.8", "224.0.0.1"} {
		t.Run(address, func(t *testing.T) {
			if listener, server, err := NewLANListener(net.ParseIP(address), 38471, http.NotFoundHandler()); err == nil {
				listener.Close()
				if server != nil {
					t.Fatal("unsafe address unexpectedly created a server")
				}
				t.Fatalf("unsafe bind address %s was accepted", address)
			}
		})
	}
}

func TestNewLANListenerRejectsInvalidPortAndHandler(t *testing.T) {
	private := net.ParseIP("192.168.1.20")
	if _, _, err := NewLANListener(private, 80, http.NotFoundHandler()); err == nil {
		t.Fatal("privileged port was accepted")
	}
	if _, _, err := NewLANListener(private, 38471, nil); err == nil {
		t.Fatal("nil handler was accepted")
	}
}
