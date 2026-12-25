package main

import (
	"context"
	"encoding/binary"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestEvaluate(t *testing.T) {
	cases := []struct {
		name  string
		d     Device
		level Level
		kind  string
	}{
		{"onvif", Device{facts: facts{OnvifTypes: "dn:NetworkVideoTransmitter"}}, LevelCamera, "camera"},
		{"rtsp", Device{Ports: []int{554}, facts: facts{RTSP: true}}, LevelCamera, "camera"},
		{"vendor only", Device{Vendor: "Hangzhou Hikvision Digital Technology Co.,Ltd."}, LevelSuspect, "suspect"},
		{"recorder", Device{Vendor: "Zhejiang Dahua Technology Co., Ltd.", facts: facts{HTTP: []string{"NVR web"}}}, LevelCamera, "recorder"},
		{"espressif", Device{Vendor: "Espressif Inc."}, LevelUnknown, "other"},
		{"tapo", Device{Vendor: "TP-Link Systems Inc", Ports: []int{2020}}, LevelSuspect, "suspect"},
		{"port 80 is not suspicious", Device{Ports: []int{80}}, LevelUnknown, "other"},
		{"554 silent", Device{Ports: []int{554}}, LevelUnknown, "other"},
		{"printer", Device{Vendor: "HP Inc.", Ports: []int{80, 9100}}, LevelSafe, "printer"},
		{"phone", Device{MAC: "da:11:22:33:44:55"}, LevelSafe, "phone"},
		{"random mac with open port", Device{MAC: "da:11:22:33:44:55", Ports: []int{80}}, LevelUnknown, "other"},
		{"tplink router", Device{Role: "gateway", Vendor: "TP-Link Systems Inc", Ports: []int{80}}, LevelSafe, "router"},
		{"tv that streams rtsp stays flagged", Device{Vendor: "LG Electronics", facts: facts{RTSP: true}}, LevelCamera, "camera"},
	}
	for _, c := range cases {
		evaluate(&c.d)
		if c.d.Level != c.level || c.d.Kind != c.kind {
			t.Errorf("%s: %s/%s (%d), want %s/%s", c.name, c.d.Level, c.d.Kind, c.d.Score, c.level, c.kind)
		}
		if len(c.d.Evidence) == 0 {
			t.Errorf("%s: no reason given", c.name)
		}
	}
}

// Arayüz teknik satırı bu ayrıntılardan kurar.
func TestEvidenceDetail(t *testing.T) {
	d := Device{Ports: []int{37777}, facts: facts{OnvifTypes: "dn:NetworkVideoTransmitter", Services: []string{"_rtsp._tcp"}}}
	evaluate(&d)
	want := []Evidence{{"onvif", "dn:NetworkVideoTransmitter"}, {"mdns_camera", "_rtsp._tcp"}, {"cam_port", "37777"}}
	if !slices.Equal(d.Evidence, want) {
		t.Errorf("%+v", d.Evidence)
	}
}

func TestOutcome(t *testing.T) {
	self, gw := &Device{Role: "self", Level: LevelSafe}, &Device{Role: "gateway", Level: LevelSafe}
	safe, unk, cam := &Device{Level: LevelSafe}, &Device{Level: LevelUnknown}, &Device{Level: LevelCamera}
	for want, ds := range map[Outcome][]*Device{
		OutcomeBlocked: {self, gw}, OutcomeNone: {self, gw, safe},
		OutcomeUnsure: {self, safe, unk}, OutcomeCamera: {self, unk, cam},
	} {
		if got := outcomeOf(ds); got != want {
			t.Errorf("got %s want %s", got, want)
		}
	}
}

func TestParseARP(t *testing.T) {
	p := netip.MustParsePrefix("192.168.1.0/24")
	for os, s := range map[string]string{
		"linux":   "IP address HW type Flags HW address Mask Device\n192.168.1.5  0x1  0x2  44:19:b6:01:02:03  *  wlan0\n192.168.1.6 0x1 0x0 00:00:00:00:00:00 * wlan0\n10.0.0.1 0x1 0x2 44:19:b6:01:02:09 * eth1",
		"windows": "Arabirim: 192.168.1.2 --- 0x7\r\n  Internet Adresi       Fiziksel Adres     Tür\r\n  192.168.1.5           44-19-b6-01-02-03     dinamik\r\n  192.168.1.255         ff-ff-ff-ff-ff-ff     statik\r\n",
		"darwin":  "? (192.168.1.5) at 44:19:b6:1:2:3 on en0 ifscope [ethernet]\n? (192.168.1.6) at (incomplete) on en0 ifscope [ethernet]",
	} {
		m := parseARP(s, p)
		if len(m) != 1 || m["192.168.1.5"] != "44:19:b6:01:02:03" {
			t.Errorf("%s: %v", os, m)
		}
	}
}

func TestGatewayParsers(t *testing.T) {
	if g := parseProcRoute("Iface Destination Gateway Flags RefCnt Use Metric Mask\nwlan0 00000000 0101A8C0 0003 0 0 600 00000000 0 0 0", "wlan0"); g != "192.168.1.1" {
		t.Error("linux", g)
	}
	if g := parseRouteGet("   route to: default\n    gateway: 192.168.1.1\n  interface: en0"); g != "192.168.1.1" {
		t.Error("darwin", g)
	}
}

func TestWindowsTables(t *testing.T) {
	p := netip.MustParsePrefix("192.168.1.0/24")
	dw := func(v ...uint32) (b []byte) {
		for _, x := range v {
			b = binary.LittleEndian.AppendUint32(b, x)
		}
		return
	}
	row := func(last byte, kind uint32) []byte {
		b := append(dw(7, 6), 0x44, 0x19, 0xb6, 1, 2, last, 0, 0)
		return append(append(b, 192, 168, 1, last), dw(kind)...)
	}
	b := append(append(dw(2), row(5, 3)...), row(6, 2)...) // ikincisi geçersiz kayıt
	if m := parseIPNetTable(b, p); len(m) != 1 || m["192.168.1.5"] != "44:19:b6:01:02:05" {
		t.Error(m)
	}
	fw := append(dw(1, 0, 0, 0), 192, 168, 1, 1)
	fw = append(fw, make([]byte, 40)...)
	if g := parseForwardTable(fw, p); g != "192.168.1.1" {
		t.Error(g)
	}
	if parseForwardTable(fw[:20], p) != "" {
		t.Error("truncated table must be ignored")
	}
}

func TestHostsAndProxy(t *testing.T) {
	h := hostsIn(netip.MustParsePrefix("192.168.1.0/24"))
	if len(h) != 254 || h[0] != "192.168.1.1" || h[253] != "192.168.1.254" {
		t.Error(len(h))
	}
	m := map[string]string{}
	for _, ip := range h {
		m[ip] = "aa:aa:aa:aa:aa:aa"
	}
	out, hidden := dropProxied(m, "192.168.1.1")
	if !hidden || len(out) != 1 {
		t.Error(hidden, len(out))
	}
}

func TestWSDiscovery(t *testing.T) {
	cam := `<s:Envelope><s:Body><d:ProbeMatches><d:ProbeMatch><d:Types>dn:NetworkVideoTransmitter</d:Types><d:Scopes>onvif://www.onvif.org/name/X</d:Scopes></d:ProbeMatch></d:ProbeMatches></s:Body></s:Envelope>`
	if !strings.Contains(parseWSDiscovery(cam), "NetworkVideoTransmitter") {
		t.Error("camera missed")
	}
	if parseWSDiscovery(`<d:ProbeMatches><d:Types>wsdp:Device pub:Computer</d:Types></d:ProbeMatches>`) != "" {
		t.Error("a Windows PC is not a camera")
	}
}

func TestWaitOff(t *testing.T) {
	old := pollEvery
	pollEvery = time.Millisecond
	defer func() { pollEvery = old }()
	yes, no := func() bool { return true }, func() bool { return false }
	seq := []bool{true, false, true, false, false, false} // tek kayıp paket sayılmamalı
	i := 0
	flaky := func() bool { v := seq[i]; i++; return v }
	if r := waitOff(context.Background(), flaky, no, yes); r != "off" || i != 6 {
		t.Error(r, i)
	}
	if r := waitOff(context.Background(), no, no, no); r != "net_lost" {
		t.Error(r)
	}
}

func TestVendor(t *testing.T) {
	if len(ouiTable()) < 30000 || !slices.Contains([]string{"Hangzhou Hikvision Digital Technology Co.,Ltd."}, vendorOf("44:19:b6:01:02:03")) {
		t.Error(len(ouiTable()), vendorOf("44:19:b6:01:02:03"))
	}
}

func TestReport(t *testing.T) {
	ds := []*Device{
		{IP: "192.168.1.42", MAC: "44:19:b6:01:02:03", Ports: []int{554}, facts: facts{RTSP: true}},
		{IP: "192.168.1.9", MAC: "24:0a:c4:01:02:03", Vendor: "Espressif Inc."},
		{IP: "192.168.1.2", Role: "self"},
	}
	for _, d := range ds {
		evaluate(d)
	}
	a := &App{lang: "tr", mine: map[string]bool{}}
	a.st = ScanState{Phase: "done", Outcome: outcomeOf(ds), Devices: ds}
	r := a.report()
	for _, want := range []string{"1 cihaz büyük ihtimalle kamera", "RTSP OPTIONS", "192.168.1.42", "Canlı görüntü"} {
		if !strings.Contains(r, want) {
			t.Errorf("missing %q in\n%s", want, r)
		}
	}
	// "Bu benim" kamera sonucunu gizlememeli, yalnızca belirsizleri elemeli.
	a.st.Devices = ds[1:]
	a.st.Outcome = OutcomeUnsure
	if a.outcome() != OutcomeUnsure {
		t.Error(a.outcome())
	}
	a.mine[ds[1].key()] = true
	if a.outcome() != OutcomeNone {
		t.Error(a.outcome())
	}
}

func TestTranslationsComplete(t *testing.T) {
	for k := range texts["tr"] {
		if texts["en"][k] == "" {
			t.Error("en missing", k)
		}
	}
	if len(texts["tr"]) != len(texts["en"]) {
		t.Error("key count differs")
	}
}
