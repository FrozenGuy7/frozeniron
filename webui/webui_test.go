package webui

import (
	"net"
	"os"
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

func TestListenFallsBackWhenPortReserved(t *testing.T) {
	defer func() { listen = net.Listen }()

	var asked []string
	listen = func(network, address string) (net.Listener, error) {
		asked = append(asked, address)
		if address == "127.0.0.1:8070" {
			return nil, &net.OpError{Op: "listen", Net: network, Err: os.NewSyscallError("bind", reservedErr)}
		}
		return net.Listen(network, address)
	}

	ln, err := Listen("127.0.0.1:8070")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer ln.Close()

	if len(asked) != 2 || asked[1] != "127.0.0.1:0" {
		t.Fatalf("listened on %q, want 127.0.0.1:8070 then 127.0.0.1:0", asked)
	}
	host, port, _ := net.SplitHostPort(ln.Addr().String())
	if host != "127.0.0.1" || port == "0" || port == "8070" {
		t.Fatalf("fallback listener on %s", ln.Addr())
	}
}

func TestListenDoesNotFallBackWhenPortInUse(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("occupying a port: %v", err)
	}
	defer busy.Close()

	calls := 0
	defer func() { listen = net.Listen }()
	listen = func(network, address string) (net.Listener, error) {
		calls++
		return net.Listen(network, address)
	}

	if ln, err := Listen(busy.Addr().String()); err == nil {
		ln.Close()
		t.Fatal("Listen succeeded on a port another listener holds")
	}
	if calls != 1 {
		t.Fatalf("Listen tried %d addresses for a port in use, want 1 (a second installer must exit)", calls)
	}
}
