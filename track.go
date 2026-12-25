package main

import (
	"cmp"
	"context"
	"slices"
	"time"
)

// tracker, fişi çek testinde cihazı MAC adresinden izler: DHCP geri gelen cihaza
// başka bir IP verebilir, eski IP'yi de başka bir cihaza dağıtabilir.
//
// ARP tablosu gitmiş cihazların kayıtlarını da tuttuğu için tek başına kanıt
// değildir; cihaz o an yanıt da vermelidir.
//
// Bazı ucuz kameralar her açılışta yeni bir MAC uydurur. O zaman geriye zamanlama
// kalır: taramada olmayan, aynı kapıları açan ve aynı yanıtı veren cihaz aranır.
type tracker struct {
	ip  string
	mac string // boşsa MAC'e güvenilemiyor, yalnızca IP izlenir

	weak      bool // yanıt verenin aynı cihaz olduğu doğrulanamadı
	lastSweep time.Time
	renewed   bool            // MAC'i de değişmiş, davranışından tanındı
	rivals    []string        // birden çok yeni cihaz benziyorsa adresleri
	known     map[string]bool // taramada görülen MAC'ler

	alive func(ip string) bool
	arp   func() map[string]string
	sweep func()               // ağdaki bütün adresleri sorup ARP tablosunu tazeler
	same  func(ip string) bool // bu adresteki cihaz aradığımız gibi mi davranıyor?
	log   func(info string)
}

// Tam tarama yüzlerce paket demektir; beklerken sık yapılmaz.
var sweepEvery = 15 * time.Second

func newTracker(ctx context.Context, d *Device, devs []*Device, n Network, gw string, log logFunc) *tracker {
	known := map[string]bool{}
	for _, x := range devs {
		known[x.MAC] = true
	}
	mac := trustedMAC(d, devs)
	return &tracker{
		ip: d.IP, mac: mac, weak: mac == "", known: known,
		alive: func(ip string) bool { return alive(ctx, ip, d.Ports) },
		arp:   func() map[string]string { return readARP(n.prefix) },
		sweep: func() {
			for i, h := range hostsIn(n.prefix) {
				if ctx.Err() != nil {
					return
				}
				if h != n.IP {
					poke(h)
				}
				if i%16 == 15 {
					sleep(ctx, 60*time.Millisecond)
				}
			}
			sleep(ctx, 1500*time.Millisecond)
		},
		same: func(ip string) bool {
			ports, f := identify(ip, gw, nil, log)
			return d.looksLike(ports, f)
		},
		log: func(info string) { log(d.IP, "TEST", info) },
	}
}

// trustedMAC: bazı Wi-Fi genişleticiler arkalarındaki her cihazı kendi MAC'iyle
// gösterir. Birden çok cihazda görülen adres kimseyi tanıtmaz.
func trustedMAC(d *Device, devs []*Device) string {
	for _, x := range devs {
		if x != d && x.MAC == d.MAC {
			return ""
		}
	}
	return d.MAC
}

// here, cihaz son bilinen adresinde mi diye bakar.
func (t *tracker) here() bool {
	if !t.alive(t.ip) {
		t.log("no answer")
		return false
	}
	if t.mac == "" {
		t.log("online")
		return true
	}
	switch mac := t.arp()[t.ip]; mac { // yanıttan sonra okunur ki kayıt taze olsun
	case t.mac:
		t.weak = false
		t.log("online, " + mac)
	case "":
		t.weak = true
		t.log("online, MAC?")
	default:
		t.log(t.ip + " is now " + mac + ", not " + t.mac)
		return false
	}
	return true
}

// elsewhere, cihazı ağdaki diğer adreslerde arar ve bulursa oradan izlemeye geçer.
func (t *tracker) elsewhere() bool {
	if t.mac == "" {
		return false
	}
	t.sweep()
	t.lastSweep = time.Now()
	var ips []string
	for ip, mac := range t.arp() {
		if mac == t.mac && ip != t.ip {
			ips = append(ips, ip)
		}
	}
	slices.Sort(ips)
	for _, ip := range ips {
		if t.alive(ip) {
			t.log(t.mac + " moved: " + t.ip + " → " + ip)
			t.ip, t.weak = ip, false
			return true
		}
	}
	return false
}

// newcomer, taramada olmayan ve aradığımız gibi davranan cihazı arar.
// Birden çok aday varsa hiçbirini seçmez. elsewhere'den sonra çağrılır.
func (t *tracker) newcomer() bool {
	if t.mac == "" {
		return false
	}
	arp, count := t.arp(), map[string]int{}
	for _, mac := range arp {
		count[mac]++
	}
	t.rivals = nil
	for ip, mac := range arp {
		if !t.known[mac] && mac != t.mac && count[mac] == 1 && t.alive(ip) && t.same(ip) {
			t.rivals = append(t.rivals, ip)
		}
	}
	slices.Sort(t.rivals)
	if len(t.rivals) != 1 {
		return false
	}
	ip := t.rivals[0]
	t.log(t.ip + " " + t.mac + " → " + ip + " " + arp[ip] + "?")
	t.ip, t.mac, t.weak, t.renewed, t.rivals = ip, arp[ip], false, true, nil
	return true
}

func (t *tracker) find() bool { return t.elsewhere() || t.newcomer() }

// back, geri gelmesi beklenen cihaza bakar; tam taramayı seyrek yapar.
func (t *tracker) back() bool {
	return t.here() || time.Since(t.lastSweep) >= sweepEvery && t.find()
}

// id, cihazın listedeki değişmez kimliğidir: IP'si test sırasında değişebilir.
func (d *Device) id() string { return cmp.Or(d.firstIP, d.IP) }

// looksLike: taramadaki kapıların hepsi açık olmalı, yanıtlar tutmalı. Tek bir
// sıradan kapı kimseyi tanıtmaz.
func (d *Device) looksLike(ports []int, f facts) bool {
	for _, p := range d.Ports {
		if !slices.Contains(ports, p) {
			return false
		}
	}
	web := slices.ContainsFunc(d.facts.HTTP, func(s string) bool { return slices.Contains(f.HTTP, s) })
	if d.facts.RTSP && !f.RTSP || len(d.facts.HTTP) > 0 && !web {
		return false
	}
	return d.facts.RTSP || web || len(d.Ports) > 1
}

// moved, cihazın yeni adresli bir kopyasını verir. Arayüz eskisini kilitsiz
// okuyor olabileceği için cihaz yerinde değiştirilmez.
func (d *Device) moved(ip, mac string) *Device {
	c := *d
	c.firstIP, c.IP = d.id(), ip
	if mac != "" && mac != d.MAC {
		old := c
		c.MAC, c.Vendor = mac, vendorOf(mac)
		if evaluate(&c); c.Score < d.Score { // yeni MAC şüpheyi azaltamaz
			c = old
			c.MAC = mac
		}
	}
	return &c
}
