package main

import (
	"context"
	"testing"
	"time"
)

// fakeNet: adres → MAC. stale, ağdan gitmiş ama tabloda kalmış kayıtlardır.
type fakeNet struct {
	online, stale  map[string]string
	known, similar map[string]bool
}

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
		known: n.known, same: func(ip string) bool { return n.similar[ip] },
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
		n := &fakeNet{online: c.online, stale: c.stale}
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
	m := d.moved("10.0.0.9", "").moved("10.0.0.12", "")
	if d.IP != "10.0.0.5" || m.IP != "10.0.0.12" || m.id() != d.id() {
		t.Error(d.IP, m.IP, m.id())
	}
}

// Her açılışta yeni MAC uyduran kamera davranışından tanınmalı.
func TestNewcomer(t *testing.T) {
	const cam, fresh, other = "00:00:11:22:40:08", "00:00:11:22:7c:31", "44:19:b6:01:02:03"
	cases := []struct {
		name    string
		online  map[string]string
		known   map[string]bool
		similar map[string]bool
		back    bool
		ip      string
		rivals  int
	}{
		{"new mac and address", map[string]string{"10.0.0.9": fresh}, nil, map[string]bool{"10.0.0.9": true}, true, "10.0.0.9", 0},
		{"new mac, same address", map[string]string{"10.0.0.5": fresh}, nil, map[string]bool{"10.0.0.5": true}, true, "10.0.0.5", 0},
		{"twin seen in the scan", map[string]string{"10.0.0.9": other}, map[string]bool{other: true}, map[string]bool{"10.0.0.9": true}, false, "10.0.0.5", 0},
		{"phone joined", map[string]string{"10.0.0.9": fresh}, nil, nil, false, "10.0.0.5", 0},
		{"two candidates", map[string]string{"10.0.0.8": other, "10.0.0.9": fresh}, nil, map[string]bool{"10.0.0.8": true, "10.0.0.9": true}, false, "10.0.0.5", 2},
	}
	for _, c := range cases {
		n := &fakeNet{online: c.online, known: c.known, similar: c.similar}
		tr := n.tracker("10.0.0.5", cam)
		if got := tr.back(); got != c.back || tr.renewed != c.back || tr.ip != c.ip || len(tr.rivals) != c.rivals {
			t.Errorf("%s: %v %+v", c.name, got, tr)
		}
	}
}

func TestLooksLike(t *testing.T) {
	cam := &Device{Ports: []int{80, 554}, facts: facts{RTSP: true, HTTP: []string{"App-webs/"}}}
	plain := &Device{Ports: []int{80}}
	for name, c := range map[string]struct {
		d     *Device
		ports []int
		f     facts
		want  bool
	}{
		"same":             {cam, []int{80, 554}, facts{RTSP: true, HTTP: []string{"App-webs/"}}, true},
		"still booting":    {cam, []int{80}, facts{HTTP: []string{"App-webs/"}}, false},
		"other web page":   {cam, []int{80, 554}, facts{RTSP: true, HTTP: []string{"nginx"}}, false},
		"one common port":  {plain, []int{80}, facts{}, false},
		"nothing to match": {&Device{}, []int{80}, facts{}, false},
	} {
		if got := c.d.looksLike(c.ports, c.f); got != c.want {
			t.Error(name, got)
		}
	}
}

func TestNewMACKeepsSuspicion(t *testing.T) {
	d := &Device{IP: "10.0.0.5", MAC: "44:19:b6:01:02:03", Vendor: "Hangzhou Hikvision Digital Technology Co.,Ltd."}
	evaluate(d)
	if m := d.moved("10.0.0.9", "da:11:22:33:44:55"); m.Level != LevelSuspect || m.MAC != "da:11:22:33:44:55" {
		t.Error(m.Level, m.MAC)
	}
}
