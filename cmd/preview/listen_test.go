package main

import (
	"net"
	"strconv"
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"
)

// freePort returns a port that nothing listens on.
func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	assert.NilError(t, err)
	port := ln.Addr().(*net.TCPAddr).Port
	err = ln.Close()
	assert.NilError(t, err)
	return port
}

func closeAll(t *testing.T, lns []net.Listener) {
	t.Helper()
	t.Cleanup(func() {
		for _, ln := range lns {
			_ = ln.Close()
		}
	})
}

func TestListenOnFreePort(t *testing.T) {
	port := freePort(t)

	lns, err := listen(port)
	assert.NilError(t, err)
	closeAll(t, lns)

	assert.Assert(t, len(lns) > 0)
	for _, ln := range lns {
		addr := ln.Addr().(*net.TCPAddr)
		assert.Check(t, addr.IP.IsLoopback(), "listening on %s, want loopback only", addr)
		assert.Check(t, cmp.Equal(addr.Port, port))
	}
}

func TestListenRefusesPortInUse(t *testing.T) {
	tests := []struct {
		name string
		host string
	}{
		{
			name: "other process on IPv4 loopback",
			host: "127.0.0.1",
		},
		{
			name: "other process on all interfaces",
			host: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			port := freePort(t)
			other, err := net.Listen("tcp", net.JoinHostPort(tt.host, strconv.Itoa(port)))
			assert.NilError(t, err)
			t.Cleanup(func() { _ = other.Close() })

			lns, err := listen(port)
			closeAll(t, lns)
			assert.Check(t, cmp.ErrorContains(err, "already in use"))
			assert.Check(t, cmp.Len(lns, 0))
		})
	}
}

func TestListenRefusesPortInUseOnIPv6Loopback(t *testing.T) {
	other, err := net.Listen("tcp", "[::1]:0")
	if err != nil {
		t.Skip("IPv6 loopback is not available")
	}
	t.Cleanup(func() { _ = other.Close() })

	lns, err := listen(other.Addr().(*net.TCPAddr).Port)
	closeAll(t, lns)
	assert.Check(t, cmp.ErrorContains(err, "already in use"))
}
