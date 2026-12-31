package test

import (
	"net"
	"testing"
)

// requireLocalTCP skips socket-backed integration checks when the current
// environment does not allow binding a loopback port.
func requireLocalTCP(t testing.TB) {
	t.Helper()
	if err := localTCPError(); err != nil {
		t.Skipf("local TCP sockets unavailable: %v", err)
	}
}

func localTCPError() error {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	_ = listener.Close()
	return nil
}

// requireLocalUDP skips UDP integration checks when the current environment
// does not allow binding a loopback port.
func requireLocalUDP(t testing.TB) {
	t.Helper()
	if err := localUDPError(); err != nil {
		t.Skipf("local UDP sockets unavailable: %v", err)
	}
}

func localUDPError() error {
	conn, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	_ = conn.Close()
	return nil
}
