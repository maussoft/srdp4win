package config

import (
	"time"

	"github.com/mevdschee/srdp4win/internal/rdp"
)

// DemoStore returns made-up connections for screenshots and demonstrations
// (srdp4win --demo). Their hosts are reserved example names that do not
// exist. The last-used times are relative to now, so the list always looks
// recently used.
func DemoStore(now time.Time) *Store {
	ago := func(d time.Duration) time.Time { return now.Add(-d) }
	const day = 24 * time.Hour
	rows := []Connection{
		{Name: "Accounting", Group: "Work", SSHHost: "gateway.example.com", SSHUser: "maurits", RDPHost: "fin-ts01", LastUsed: ago(9 * day)},
		{Name: "Build server", Group: "Work", SSHHost: "gateway.example.com", SSHUser: "maurits", RDPHost: "build01", LastUsed: ago(day + 2*time.Hour)},
		{Name: "Home PC", Group: "Home", SSHHost: "home.example.net", SSHUser: "maurits", RDPHost: "192.168.1.20", LastUsed: ago(3 * day)},
		{Name: "Media server", Group: "Home", SSHHost: "home.example.net", SSHUser: "maurits", RDPHost: "localhost"},
		{Name: "Office desktop", Group: "Work", SSHHost: "gateway.example.com", SSHUser: "maurits", RDPHost: "desktop-17", LastUsed: ago(20 * time.Minute)},
		{Name: "Test VM", Group: "Lab", SSHHost: "lab.example.org", SSHUser: "admin", RDPHost: "win11-vm0", LastUsed: ago(2 * time.Hour)},
	}
	s := &Store{}
	for _, c := range rows {
		c.Options = rdp.DefaultOptions()
		s.Put(c)
	}
	return s
}
