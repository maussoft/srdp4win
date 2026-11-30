package config

import (
	"strings"
	"testing"
	"time"

	"github.com/mevdschee/srdp4win/internal/rdp"
)

func TestDemoStore(t *testing.T) {
	now := time.Date(2026, 11, 22, 16, 12, 0, 0, time.UTC)
	s := DemoStore(now)
	if len(s.Connections) == 0 {
		t.Fatal("no connections")
	}
	ids, never := map[string]bool{}, 0
	for _, c := range s.Connections {
		if err := c.Validate(); err != nil {
			t.Errorf("%s: %v", c.Name, err)
		}
		if c.Name == "" || c.ID == "" || ids[c.ID] {
			t.Errorf("%q: no name, or no ID of its own (%q)", c.Name, c.ID)
		}
		ids[c.ID] = true
		// Only names that are reserved for examples: nothing real is dialled.
		host := c.SSHHost
		if !strings.HasSuffix(host, ".example.com") && !strings.HasSuffix(host, ".example.net") && !strings.HasSuffix(host, ".example.org") {
			t.Errorf("%s: SSH host %q is not an example name", c.Name, host)
		}
		if c.RDPPassword != "" || c.SavePassword {
			t.Errorf("%s: has a password", c.Name)
		}
		if c.Options != rdp.DefaultOptions() {
			t.Errorf("%s: options are not the defaults", c.Name)
		}
		if c.LastUsed.IsZero() {
			never++
		} else if !c.LastUsed.Before(now) {
			t.Errorf("%s: last used %v is not before now", c.Name, c.LastUsed)
		}
	}
	if never != 1 {
		t.Errorf("%d connections were never used, want 1", never)
	}

	// Every call gives a store of its own.
	s.Delete(s.Connections[0].ID)
	if again := DemoStore(now); len(again.Connections) != len(s.Connections)+1 {
		t.Errorf("got %d connections after a delete in another store", len(again.Connections))
	}
}
