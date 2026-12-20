package delivery

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"
)

// NewLANListener binds only the explicitly selected private unicast address.
// It never falls back to a wildcard, loopback or another interface.
func NewLANListener(address net.IP, port int, handler http.Handler) (net.Listener, *http.Server, error) {
	if address.To4() == nil || !address.IsPrivate() {
		return nil, nil, errors.New("LAN delivery requires an explicitly selected private unicast IPv4 address")
	}
	if port < 1024 || port > 65535 {
		return nil, nil, errors.New("LAN delivery port must be between 1024 and 65535")
	}
	if handler == nil {
		return nil, nil, errors.New("LAN delivery handler is required")
	}
	listener, err := net.Listen("tcp4", net.JoinHostPort(address.String(), strconv.Itoa(port)))
	if err != nil {
		return nil, nil, fmt.Errorf("bind LAN delivery to selected interface: %w", err)
	}
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    8 << 10,
	}
	return listener, server, nil
}
