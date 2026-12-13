package instance

import (
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRegisterList(t *testing.T) {
	dir = t.TempDir()
	defer func() { dir = "" }()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port

	remove, err := Register(Instance{PID: os.Getpid(), Host: "0.0.0.0", Port: port, Target: "/docs", Started: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	// A record whose process is gone is stale and gets cleaned up.
	if os.WriteFile(filepath.Join(dir, "999999999.json"), []byte(`{"pid":999999999,"port":1}`), 0o600) != nil {
		t.Fatal("write stale record")
	}

	list, err := List()
	if err != nil || len(list) != 1 || list[0].Port != port || list[0].Target != "/docs" {
		t.Fatalf("List: %+v %v", list, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "999999999.json")); !os.IsNotExist(err) {
		t.Error("stale record not removed")
	}

	// Not listening any more: not running.
	ln.Close()
	if list, _ := List(); len(list) != 0 {
		t.Errorf("closed listener still listed: %+v", list)
	}

	remove()
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("records left: %v", entries)
	}
}
