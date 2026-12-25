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
type tracker struct {
	ip  string
	mac string // boşsa MAC'e güvenilemiyor, yalnızca IP izlenir

	weak      bool // yanıt verenin aynı cihaz olduğu doğrulanamadı
	lastSweep time.Time

	alive func(ip string) bool
	arp   func() map[string]string
	sweep func() // ağdaki bütün adresleri sorup ARP tablosunu tazeler
	log   func(info string)
}

// Tam tarama yüzlerce paket demektir; beklerken sık yapılmaz.
var sweepEvery = 15 * time.Second

func newTracker(ctx context.Context, d *Device, devs []*Device, n Network, log logFunc) *tracker {
	mac := trustedMAC(d, devs)
	return &tracker{
		ip: d.IP, mac: mac, weak: mac == "",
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

// back, geri gelmesi beklenen cihaza bakar; tam taramayı seyrek yapar.
func (t *tracker) back() bool {
	return t.here() || time.Since(t.lastSweep) >= sweepEvery && t.elsewhere()
}

// id, cihazın listedeki değişmez kimliğidir: IP'si test sırasında değişebilir.
func (d *Device) id() string { return cmp.Or(d.firstIP, d.IP) }

// moved, cihazın yeni adresli bir kopyasını verir. Arayüz eskisini kilitsiz
// okuyor olabileceği için cihaz yerinde değiştirilmez.
func (d *Device) moved(ip string) *Device {
	c := *d
	c.firstIP, c.IP = d.id(), ip
	return &c
}
