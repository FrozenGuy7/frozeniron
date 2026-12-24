package webui

import (
	"net"
	"testing"
)

func TestListenFailsWhenAddressInUse(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("occupying a port: %v", err)
	}
	defer busy.Close()

	ln, err := Listen(busy.Addr().String())
	if err == nil {
		ln.Close()
		t.Fatalf("Listen succeeded on %s, which another listener already holds", busy.Addr())
	}
}
