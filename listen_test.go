package main

import (
	"net"
	"testing"
)

func TestListenPortInUse(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	port := busy.Addr().(*net.TCPAddr).Port

	// A port the user asked for: fail, don't move.
	if ln, _, err := listen("127.0.0.1", port, false); err == nil {
		ln.Close()
		t.Fatal("explicit port in use: want error")
	} else if !addrInUse(err) {
		t.Errorf("explicit port error: %v", err)
	}

	// The default port: take the next free one and report the skipped ones.
	ln, skipped, err := listen("127.0.0.1", port, true)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	got := ln.Addr().(*net.TCPAddr).Port
	if got <= port || len(skipped) != got-port || skipped[0] != port {
		t.Errorf("auto port: got %d, skipped %v, started at %d", got, skipped, port)
	}
}

func TestBusyNote(t *testing.T) {
	for _, c := range []struct {
		busy []int
		got  int
		want string
	}{
		{[]int{8080}, 8081, "port 8080 is in use, using 8081"},
		{[]int{8080, 8081}, 8082, "ports 8080 and 8081 are in use, using 8082"},
		{[]int{8080, 8081, 8082}, 8083, "ports 8080, 8081 and 8082 are in use, using 8083"},
	} {
		if s := busyNote(c.busy, c.got); s != c.want {
			t.Errorf("busyNote(%v) = %q, want %q", c.busy, s, c.want)
		}
	}
}
