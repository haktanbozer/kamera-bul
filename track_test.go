package main

import (
	"context"
	"testing"
	"time"
)

// fakeNet: adres → MAC. stale, ağdan gitmiş ama tabloda kalmış kayıtlardır.
type fakeNet struct{ online, stale map[string]string }

func (n *fakeNet) tracker(ip, mac string) *tracker {
	return &tracker{
		ip: ip, mac: mac, weak: mac == "",
		alive: func(ip string) bool { return n.online[ip] != "" },
		arp: func() map[string]string {
			m := map[string]string{}
			for _, src := range []map[string]string{n.stale, n.online} {
				for ip, mac := range src {
					m[ip] = mac
				}
			}
			return m
		},
		sweep: func() {}, log: func(string) {},
	}
}

func TestTracker(t *testing.T) {
	const cam, phone = "44:19:b6:01:02:03", "da:11:22:33:44:55"
	cases := []struct {
		name          string
		online, stale map[string]string
		mac           string
		here, back    bool
		ip            string
	}{
		{"same address", map[string]string{"10.0.0.5": cam}, nil, cam, true, true, "10.0.0.5"},
		{"gone, stale entry", nil, map[string]string{"10.0.0.5": cam}, cam, false, false, "10.0.0.5"},
		{"new address", map[string]string{"10.0.0.9": cam}, map[string]string{"10.0.0.5": cam}, cam, false, true, "10.0.0.9"},
		{"address taken by a phone", map[string]string{"10.0.0.5": phone}, nil, cam, false, false, "10.0.0.5"},
		{"taken and moved", map[string]string{"10.0.0.5": phone, "10.0.0.9": cam}, nil, cam, false, true, "10.0.0.9"},
		{"untrusted mac follows the address", map[string]string{"10.0.0.5": phone}, nil, "", true, true, "10.0.0.5"},
	}
	for _, c := range cases {
		n := &fakeNet{c.online, c.stale}
		if got := n.tracker("10.0.0.5", c.mac).here(); got != c.here {
			t.Errorf("%s: here %v", c.name, got)
		}
		tr := n.tracker("10.0.0.5", c.mac)
		if got := tr.back(); got != c.back || tr.ip != c.ip || tr.weak != (c.mac == "") {
			t.Errorf("%s: back %v ip %s weak %v", c.name, got, tr.ip, tr.weak)
		}
	}
}

func TestSweepIsThrottled(t *testing.T) {
	n, sweeps := &fakeNet{}, 0
	tr := n.tracker("10.0.0.5", "44:19:b6:01:02:03")
	tr.sweep = func() { sweeps++ }
	for range 5 {
		tr.back()
	}
	if sweeps != 1 {
		t.Error(sweeps)
	}
}

func TestTrustedMAC(t *testing.T) {
	a, b, c := &Device{IP: "10.0.0.5", MAC: "x"}, &Device{IP: "10.0.0.6", MAC: "x"}, &Device{IP: "10.0.0.7", MAC: "y"}
	ds := []*Device{a, b, c}
	if trustedMAC(a, ds) != "" || trustedMAC(c, ds) != "y" {
		t.Error("shared MAC must not identify a device")
	}
}

// Yalnızca adres değiştiren cihaz "kayboldu" sayılmamalı.
func TestWaitOffMoved(t *testing.T) {
	old, limit := pollEvery, offLimit
	pollEvery, offLimit = time.Millisecond, 50*time.Millisecond
	defer func() { pollEvery, offLimit = old, limit }()
	n := &fakeNet{online: map[string]string{"10.0.0.9": "44:19:b6:01:02:03"}}
	tr := n.tracker("10.0.0.5", "44:19:b6:01:02:03")
	if r := waitOff(context.Background(), tr.here, tr.elsewhere, func() bool { return true }); r != "not_off" || tr.ip != "10.0.0.9" {
		t.Error(r, tr.ip)
	}
}

func TestMovedKeepsIdentity(t *testing.T) {
	d := &Device{IP: "10.0.0.5"}
	m := d.moved("10.0.0.9").moved("10.0.0.12")
	if d.IP != "10.0.0.5" || m.IP != "10.0.0.12" || m.id() != d.id() {
		t.Error(d.IP, m.IP, m.id())
	}
}
