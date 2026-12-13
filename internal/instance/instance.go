// Package instance keeps track of the mds servers running on this machine.
//
// Each server writes a small JSON record named after its process id into a
// per-user directory when it starts listening and removes it when it exits.
// A record whose process is gone, or no longer listens on its port, is stale
// and is removed the next time the records are listed.
package instance

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Instance describes one running server.
type Instance struct {
	PID     int       `json:"pid"`
	Host    string    `json:"host"`
	Port    int       `json:"port"`
	Target  string    `json:"target"` // absolute path served, or "stdin"
	Version string    `json:"version"`
	Started time.Time `json:"started"`
}

// dir overrides the record directory; tests set it.
var dir string

// Dir is where the records are kept.
func Dir() (string, error) {
	if dir != "" {
		return dir, nil
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "mds", "instances"), nil
}

func recordPath(d string, pid int) string {
	return filepath.Join(d, strconv.Itoa(pid)+".json")
}

// Register records inst and returns a function that removes the record.
func Register(inst Instance) (remove func(), err error) {
	d, err := Dir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(d, 0o700); err != nil {
		return nil, err
	}
	data, err := json.Marshal(inst)
	if err != nil {
		return nil, err
	}
	path := recordPath(d, inst.PID)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return nil, err
	}
	return func() { os.Remove(path) }, nil
}

// List returns the running instances ordered by port, removing stale records.
func List() ([]Instance, error) {
	d, err := Dir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(d)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var list []Instance
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		path := filepath.Join(d, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var inst Instance
		if json.Unmarshal(data, &inst) != nil || inst.PID <= 0 || !Running(inst) {
			os.Remove(path)
			continue
		}
		list = append(list, inst)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Port < list[j].Port })
	return list, nil
}

// Running reports whether inst's process is alive and still listening.
func Running(inst Instance) bool {
	if !alive(inst.PID) {
		return false
	}
	c, err := net.DialTimeout("tcp", DialAddr(inst), 500*time.Millisecond)
	if err != nil {
		return false
	}
	c.Close()
	return true
}

// DialAddr is the address a client on this machine reaches inst at.
func DialAddr(inst Instance) string {
	host := inst.Host
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
		host = "127.0.0.1"
		if ip != nil && ip.To4() == nil {
			host = "::1"
		}
	}
	return net.JoinHostPort(host, strconv.Itoa(inst.Port))
}

// Stop ends inst and waits for it to exit.
func Stop(inst Instance) error {
	if err := terminate(inst.PID); err != nil {
		return fmt.Errorf("stop pid %d: %w", inst.PID, err)
	}
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		if !alive(inst.PID) {
			if d, err := Dir(); err == nil {
				os.Remove(recordPath(d, inst.PID))
			}
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("pid %d did not exit", inst.PID)
}
