package main

import (
	"fmt"
	"net"
	"strconv"
	"time"
)

// loopbackHosts are the addresses the server listens on. Listening only on
// loopback keeps the preview private to this computer.
var loopbackHosts = []string{"127.0.0.1", "::1"}

// listen opens a listener on each loopback address for port. It returns an
// error if another process already serves the port.
//
// A failed bind is not enough to detect that. On macOS, Go's listeners set
// SO_REUSEADDR, which lets a wildcard listener and a loopback listener share
// a port, so the browser could reach the other process. listen therefore
// first tries to connect to the port, and stops if anything answers.
func listen(port int) ([]net.Listener, error) {
	inUse := fmt.Errorf("port %d is already in use by another process. "+
		"Stop it, or pass -port to choose a different one", port)

	for _, host := range loopbackHosts {
		addr := net.JoinHostPort(host, strconv.Itoa(port))
		conn, err := net.DialTimeout("tcp", addr, 500*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return nil, inUse
		}
	}

	var lns []net.Listener
	for i, host := range loopbackHosts {
		ln, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
		if err != nil {
			// IPv4 loopback is required. IPv6 loopback is optional, because
			// some machines have IPv6 turned off.
			if i == 0 {
				return nil, fmt.Errorf("%w: %w", inUse, err)
			}
			continue
		}
		lns = append(lns, ln)
	}
	return lns, nil
}
