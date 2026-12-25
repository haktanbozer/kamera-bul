package main

import (
	"bytes"
	"crypto/aes"
	"crypto/md5"
	"encoding/binary"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

func val(cs []Claim, field string) string { return pick(cs, field).Value }

func TestVendorParsers(t *testing.T) {
	tapo := append(make([]byte, 16), `{"error_code":0,"result":{"device_type":"SMART.IPCAMERA","device_model":"C200(EU)","ip":"192.168.1.5"}}`...)
	kasa := kasaXOR([]byte(`{"system":{"get_sysinfo":{"model":"HS110(EU)","type":"IOT.SMARTPLUGSWITCH","alias":"Lamba"}}}`), true)
	kasaCam := kasaXOR([]byte(`{"system":{"get_sysinfo":{"system":{"model":"KC100(US)","type":"IOT.IPCAMERA","alias":"Oda"}}}}`), true)
	sadp := []byte(`<?xml version="1.0" encoding="UTF-8"?><ProbeMatch><Uuid>x</Uuid><DeviceDescription>DS-2CD2042WD-I</DeviceDescription><DeviceSN>DS-2CD1</DeviceSN></ProbeMatch>`)
	nvr := []byte(`<ProbeMatch><DeviceDescription>DS-7608NI-K2</DeviceDescription></ProbeMatch>`)
	dahua := append(dahuaProbe()[:32], `{"mac":"x","method":"client.notifyDevInfo","params":{"deviceInfo":{"DeviceType":"IPC-HDW1431S","DeviceClass":"IPC","MachineName":"Koridor","Vendor":"General"}}}`+"\n\x00"...)
	upnp := []byte(`<root xmlns="urn:schemas-upnp-org:device-1-0"><device><deviceType>urn:schemas-upnp-org:device:MediaRenderer:1</deviceType><friendlyName>Salon TV</friendlyName><manufacturer>LG Electronics</manufacturer><modelName>OLED55</modelName><deviceList><device><modelName>ic</modelName></device></deviceList></device></root>`)
	for _, c := range []struct {
		name                     string
		cs                       []Claim
		brand, model, kind, call string
	}{
		{"tapo", parseTPLink(tapo), "TP-Link Tapo", "C200", "camera", ""},
		{"kasa plug", parseKasa(kasa), "TP-Link", "HS110", "plug", "Lamba"},
		{"kasa cam", parseKasa(kasaCam), "TP-Link", "KC100", "camera", "Oda"},
		{"hikvision", parseSADP(sadp), "Hikvision", "DS-2CD2042WD-I", "camera", ""},
		{"hikvision nvr", parseSADP(nvr), "Hikvision", "DS-7608NI-K2", "recorder", ""},
		{"dahua", parseDahua(dahua), "Dahua", "IPC-HDW1431S", "camera", "Koridor"},
		{"upnp", upnpClaims(upnp), "LG Electronics", "OLED55", "media", "Salon TV"},
		{"homekit cam", txtClaims("_hap._tcp", "Göz", []string{"md=Cam 2", "ci=17"}), "", "Cam 2", "camera", "Göz"},
		{"homekit plug", txtClaims("_hap._tcp", "Priz", []string{"md=Eve", "ci=7"}), "", "Eve", "plug", "Priz"},
	} {
		if val(c.cs, "brand") != c.brand || val(c.cs, "model") != c.model || val(c.cs, "type") != c.kind || val(c.cs, "name") != c.call {
			t.Errorf("%s: %+v", c.name, c.cs)
		}
	}
	sc := onvifClaims("dn:NetworkVideoTransmitter onvif://www.onvif.org/name/HIKVISION%20DS onvif://www.onvif.org/hardware/DS-2CD onvif://www.onvif.org/location/country/china onvif://www.onvif.org/location/Giri%C5%9F")
	if val(sc, "name") != "HIKVISION DS" || val(sc, "model") != "DS-2CD" || val(sc, "place") != "Giriş" {
		t.Errorf("onvif %+v", sc)
	}
}

func TestTuya(t *testing.T) {
	plain := []byte(`{"ip":"192.168.1.9","gwId":"abc","productKey":"k","version":"3.3"}`)
	pad := 16 - len(plain)%16
	padded := append(slices.Clone(plain), bytes.Repeat([]byte{byte(pad)}, pad)...)
	key := md5.Sum([]byte("yGAdlopoPVldABfn"))
	c, _ := aes.NewCipher(key[:])
	enc := make([]byte, len(padded))
	for i := 0; i < len(enc); i += 16 {
		c.Encrypt(enc[i:], padded[i:i+16])
	}
	frame := func(body []byte) []byte {
		b := binary.BigEndian.AppendUint32(nil, 0x55AA)
		b = append(b, make([]byte, 16)...)
		return append(append(b, body...), make([]byte, 8)...)
	}
	for n, b := range map[string][]byte{"3.1": frame(plain), "3.3": frame(enc)} {
		if val(parseTuya(b), "brand") != "Tuya" {
			t.Error(n)
		}
	}
}

// Ağdan gelen bozuk veri programı düşürmemeli, uydurma bilgi üretmemeli.
func FuzzParsers(f *testing.F) {
	f.Add([]byte("\x00\x00\x55\xaa"))
	f.Add(kasaQuery)
	f.Add(dahuaProbe())
	f.Add([]byte(sadpProbe))
	f.Add(nbstatQuery())
	f.Fuzz(func(t *testing.T, b []byte) {
		parseTPLink(b)
		parseKasa(b)
		parseSADP(b)
		parseDahua(b)
		parseTuya(b)
		parseNBSTAT(b)
		parsePTR(b)
		parseMDNS(b)
		upnpClaims(b)
		onvifClaims(string(b))
		ssdpLocation(b, "192.168.1.5")
	})
}

func TestNBSTAT(t *testing.T) {
	entry := func(n string, suffix, flags byte) []byte {
		return append([]byte(n+strings.Repeat(" ", 15-len(n))), suffix, flags, 0)
	}
	b := append(make([]byte, 56), 2)
	b = append(append(b, entry("WORKGROUP", 0, 0x80)...), entry("LAPTOP-AYSE", 0, 4)...)
	if n := parseNBSTAT(b); n != "LAPTOP-AYSE" {
		t.Error(n)
	}
}

func TestMDNSDetails(t *testing.T) {
	n := dnsmessage.MustNewName
	m := dnsmessage.Message{Header: dnsmessage.Header{Response: true},
		Answers: []dnsmessage.Resource{{Header: dnsmessage.ResourceHeader{Name: n("_hap._tcp.local."), Class: 1}, Body: &dnsmessage.PTRResource{PTR: n("Kapi._hap._tcp.local.")}},
			{Header: dnsmessage.ResourceHeader{Name: n("_ipp._tcp.local."), Class: 1}, Body: &dnsmessage.PTRResource{PTR: n("Yazici._ipp._tcp.local.")}}},
		Additionals: []dnsmessage.Resource{{Header: dnsmessage.ResourceHeader{Name: n("Kapi._hap._tcp.local."), Class: 1}, Body: &dnsmessage.TXTResource{TXT: []string{"md=Bell", "ci=18"}}}}}
	b, _ := m.Pack()
	r := parseMDNS(b)
	if val(r.claims, "type") != "camera" || len(r.services) != 2 || !slices.Equal(r.instances, []string{"Yazici._ipp._tcp.local."}) {
		t.Errorf("%+v", r)
	}
}

func TestLocationStaysOnDevice(t *testing.T) {
	r := func(u string) string {
		return ssdpLocation([]byte("HTTP/1.1 200 OK\r\nLOCATION: "+u+"\r\n\r\n"), "192.168.1.5")
	}
	if r("http://192.168.1.5:80/d.xml") == "" {
		t.Error("own address rejected")
	}
	for _, u := range []string{"http://192.168.1.1/reboot", "http://example.com/x", "https://192.168.1.5/", "http://a@192.168.1.5/"} {
		if r(u) != "" {
			t.Error("accepted", u)
		}
	}
	if b := broadcastOf(netip.MustParsePrefix("192.168.4.0/22")); b != "192.168.7.255" {
		t.Error(b)
	}
}

func TestSelfReportRules(t *testing.T) {
	plug := claim("TP-Link", "brand", "TP-Link Tapo", "model", "P100", "type", "plug")
	cases := []struct {
		name  string
		d     Device
		level Level
		sure  string
	}{
		{"plug says plug", Device{facts: facts{Claims: plug}}, LevelSafe, "medium"},
		{"plug with camera port", Device{Ports: []int{554}, facts: facts{Claims: plug}}, LevelSuspect, "medium"},
		{"plug that streams", Device{Ports: []int{554}, facts: facts{Claims: plug, RTSP: true}}, LevelCamera, "high"},
		{"tapo camera without open ports", Device{facts: facts{Claims: claim("TP-Link", "brand", "TP-Link Tapo", "model", "C200", "type", "camera")}}, LevelCamera, "high"},
		{"sources disagree", Device{facts: facts{Claims: append(claim("HomeKit", "type", "camera"), plug...)}}, LevelCamera, "high"},
		{"tuya stays unknown", Device{Vendor: "Tuya Smart Inc.", facts: facts{Claims: claim("Tuya", "brand", "Tuya")}}, LevelUnknown, "low"},
		{"camera-like name only", Device{facts: facts{Claims: claim("DNS", "name", "ipcam-01")}}, LevelSuspect, "medium"},
		{"laptop by name", Device{facts: facts{Claims: claim("NetBIOS", "name", "LAPTOP-AYSE")}}, LevelSafe, "medium"},
		{"vendor guess", Device{Vendor: "HP Inc."}, LevelSafe, "low"},
	}
	for _, c := range cases {
		evaluate(&c.d)
		if strings.HasPrefix(c.name, "plug with") && c.d.Evidence[0].Code != "conflict" {
			t.Error("conflict must come first", c.d.Evidence)
		}
		if c.d.Level != c.level || c.d.Sure != c.sure {
			t.Errorf("%s: %s/%s score %d %v", c.name, c.d.Level, c.d.Sure, c.d.Score, c.d.Evidence)
		}
	}
}

func TestReportHidesPersonalNames(t *testing.T) {
	ds := []*Device{
		{IP: "192.168.1.7", facts: facts{Claims: claim("NetBIOS", "name", "LAPTOP-AYSE")}},
		{IP: "192.168.1.8", facts: facts{Claims: claim("UPnP", "name", "Mehmet TV", "model", "X1", "type", "media")}},
		{IP: "192.168.1.9", facts: facts{Claims: claim("Dahua DHIP", "name", "Koridor", "type", "camera")}},
	}
	for _, d := range ds {
		evaluate(d)
	}
	for lang := range texts {
		a := &App{lang: lang, mine: map[string]bool{}, st: ScanState{Phase: "done", Outcome: OutcomeCamera, Devices: ds}}
		r := a.report()
		if strings.Contains(r, "AYSE") || strings.Contains(r, "Mehmet") || !strings.Contains(r, "Koridor") {
			t.Error(r)
		}
		for _, d := range ds { // her bulgunun çevirisi olmalı
			for _, e := range d.Evidence {
				if texts[lang]["e_"+e.Code] == "" || a.tech(e, d) == "" {
					t.Error(lang, e)
				}
			}
			if texts[lang]["k_"+d.Kind] == "" {
				t.Error(d.Kind)
			}
		}
	}
}

func TestOwnComputerName(t *testing.T) {
	d := selfDevice(Network{IP: "192.168.1.2"})
	host := d.facts.Claims[0].Value
	evaluate(d)
	a := &App{lang: "tr", mine: map[string]bool{}, st: ScanState{Phase: "done", Devices: []*Device{d}}}
	if a.name(d) != host+" (Bu bilgisayar)" || d.Level != LevelSafe {
		t.Error(a.name(d), d.Level)
	}
	if strings.Contains(a.report(), host) {
		t.Error("own name must stay out of the report")
	}
}

func TestFloodIsBounded(t *testing.T) {
	f, s := &found{}, &Scanner{}
	for i := range 20000 {
		f.add(Claim{"mDNS", "name", strings.Repeat("x", i%50) + string(rune('a'+i%26))})
		s.log("192.168.1.5", "MDNS", "spam")
	}
	if len(f.claims) > maxClaims || len(s.events) > maxEvents {
		t.Error(len(f.claims), len(s.events))
	}
}

func TestRefind(t *testing.T) {
	old := Network{Iface: "wlan0", IP: "192.168.1.5", Range: "192.168.1.0/24"}
	if n, ok := refind(old, []Network{{Iface: "wlan0", IP: "192.168.1.9", Range: "192.168.1.0/24"}}); !ok || n.IP != "192.168.1.9" {
		t.Error("new address on the same network must be used")
	}
	if _, ok := refind(old, []Network{{Iface: "wlan0", Range: "10.0.0.0/24"}}); ok {
		t.Error("a different network must not be scanned silently")
	}
}

// Aynı anda başlat, durdur, oku ve test et: yarış veya kilitlenme olmamalı.
func TestScannerConcurrency(t *testing.T) {
	s := &Scanner{}
	n := Network{Iface: "lo", IP: "127.0.0.1", Range: "127.0.0.0/29", prefix: netip.MustParsePrefix("127.0.0.0/29")}
	var wg sync.WaitGroup
	end := time.Now().Add(6 * time.Second)
	for _, f := range []func(){
		func() { s.Start(n) }, func() { time.Sleep(50 * time.Millisecond); s.Stop() },
		func() { s.Snapshot(0) }, func() { s.UnplugStep("begin", "127.0.0.2"); s.StopUnplug() },
	} {
		wg.Go(func() {
			for time.Now().Before(end) {
				f()
				time.Sleep(time.Millisecond)
			}
		})
	}
	wg.Wait()
	s.Stop()
	for i := 0; ; i++ {
		if st, _, _, _ := s.Snapshot(0); !st.Running {
			break
		}
		if i > 200 {
			t.Fatal("scan did not stop")
		}
		time.Sleep(50 * time.Millisecond)
	}
}
