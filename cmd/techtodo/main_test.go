package main

import (
	"net"
	"testing"
)

// The app will give access to a shell, so other computers must not reach it.
func TestAddrIsLocalOnly(t *testing.T) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		t.Errorf("addr = %q, want a loopback IP address", addr)
	}
}
