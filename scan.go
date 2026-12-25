package main

import (
	"cmp"
	"context"
	"fmt"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

type ScanState struct {
	Running  bool
	Phase    string // search, identify, done, error
	Progress int
	Network  Network
	Outcome  Outcome
	Hidden   bool // modem başkaları adına yanıt veriyor: izolasyon
	Finished time.Time
	Devices  []*Device
}

// Event, canlı günlükteki bir satırdır: hangi cihaz, hangi protokol, ne dedi.
type Event struct {
	Time            time.Time
	IP, Proto, Info string
}

// Bir cihaz bizi yanıta boğmaya çalışsa bile bellek ve pencere etkilenmemeli.
const (
	maxEvents = 5000
	maxClaims = 40 // cihaz başına
)

type logFunc func(ip, proto, info string)

type Scanner struct {
	mu       sync.Mutex
	st       ScanState
	unplug   UnplugState
	cancel   context.CancelFunc // fişi çek testi
	stopScan context.CancelFunc
	events   []Event
	version  int // her değişiklikte artar; arayüz neyi yenileyeceğini bundan anlar
}

func (s *Scanner) log(ip, proto, info string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.events) >= maxEvents {
		return
	}
	if len(s.events) == maxEvents-1 {
		ip, proto, info = "", "", "…"
	}
	s.events = append(s.events, Event{time.Now(), ip, proto, info})
}

// Stop taramayı yarıda keser. O ana kadar bulunanlar listede kalır.
func (s *Scanner) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopScan != nil {
		s.stopScan()
	}
}

// Snapshot arayüzün kilitsiz okuyabileceği bir kopya verir.
func (s *Scanner) Snapshot(eventsFrom int) (ScanState, UnplugState, []Event, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.st
	st.Devices = slices.Clone(s.st.Devices)
	return st, s.unplug, slices.Clone(s.events[min(eventsFrom, len(s.events)):]), s.version
}

func (s *Scanner) set(f func(*ScanState)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f(&s.st)
	s.version++
}

// Start, tarama zaten sürüyorsa false döner.
func (s *Scanner) Start(n Network) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.st.Running {
		return false
	}
	s.stopUnplugLocked()
	s.st = ScanState{Running: true, Phase: "search", Network: n, Devices: []*Device{}}
	s.events = nil
	s.version++
	ctx, cancel := context.WithCancel(context.Background())
	s.stopScan = cancel
	go func() {
		defer cancel()
		s.scan(ctx, n)
	}()
	return true
}

func (s *Scanner) scan(ctx context.Context, n Network) {
	stopped := func() bool {
		if ctx.Err() == nil {
			return false
		}
		s.set(func(st *ScanState) { st.Running, st.Phase, st.Finished = false, "stopped", time.Now() })
		return true
	}
	hosts := hostsIn(n.prefix)
	gw := gatewayOf(n)

	annCh := make(chan map[string]*found, 1)
	go func() { annCh <- announcements(ctx, n.IP, n.prefix, 8*time.Second, s.log) }()
	s.log(n.IP, "ARP", fmt.Sprintf("Who has %s? (%d)", n.Range, len(hosts)))

	for round := range 2 {
		for i, h := range hosts {
			if ctx.Err() != nil {
				break
			}
			if h != n.IP {
				poke(h)
			}
			if i%16 == 15 {
				time.Sleep(60 * time.Millisecond) // ağı yormadan, yavaş yavaş
			}
			if i%32 == 0 {
				p := (round*len(hosts) + i) * 35 / (2 * len(hosts))
				s.set(func(st *ScanState) { st.Progress = p })
			}
		}
		sleep(ctx, 1500*time.Millisecond)
	}
	ann := <-annCh
	if stopped() {
		return
	}
	macs, hidden := dropProxied(readARP(n.prefix), gw)

	devs := map[string]*Device{n.IP: selfDevice(n)}
	get := func(ip string) *Device {
		if devs[ip] == nil {
			devs[ip] = &Device{IP: ip}
		}
		return devs[ip]
	}
	if gw != "" && n.prefix.Contains(netip.MustParseAddr(gw)) {
		get(gw).Role = "gateway"
	}
	for ip, mac := range macs {
		if ip != n.IP {
			get(ip).MAC = mac
			s.log(ip, "ARP", ip+" is at "+mac)
		}
	}
	for ip, f := range ann {
		if ip == n.IP {
			continue
		}
		d := get(ip)
		d.facts = facts{OnvifTypes: f.onvif, SSDP: f.ssdp, Services: f.services, Claims: f.claims, locations: f.locations}
	}

	var list []*Device
	for _, d := range devs {
		d.Vendor, d.Ports = vendorOf(d.MAC), []int{}
		list = append(list, d)
	}
	s.set(func(st *ScanState) { st.Phase, st.Progress, st.Hidden = "identify", 40, hidden })

	sem := make(chan struct{}, 12)
	var wg sync.WaitGroup
	for _, d := range list {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			if ctx.Err() != nil {
				return
			}
			if d.Role != "self" { // kendi bilgisayarını yoklamaya gerek yok
				ports, f := identify(d.IP, gw, d.facts.locations, s.log)
				slices.Sort(ports)
				if ports != nil {
					d.Ports = ports
				}
				d.facts.RTSP, d.facts.Banner, d.facts.HTTP = f.RTSP, f.Banner, f.HTTP
				d.facts.Claims = append(d.facts.Claims, f.Claims...)
			}
			evaluate(d)
			s.set(func(st *ScanState) {
				st.Devices = append(st.Devices, d)
				sortDevices(st.Devices)
				st.Progress = 40 + 60*len(st.Devices)/len(list)
			})
		})
	}
	wg.Wait()
	if stopped() {
		return
	}
	s.set(func(st *ScanState) {
		st.Running, st.Phase, st.Progress = false, "done", 100
		st.Outcome, st.Finished = outcomeOf(st.Devices), time.Now()
	})
}

// selfDevice: kendi bilgisayarımızın adını ağa sormadan sistemden alırız.
func selfDevice(n Network) *Device {
	host, _ := os.Hostname()
	return &Device{IP: n.IP, MAC: n.mac, Role: "self", facts: facts{Claims: claim("Sistem", "name", host)}}
}

// dropProxied: bazı misafir ağlarında modem bütün adresler için kendi MAC'iyle
// yanıt verir. Bunlar gerçek cihaz değildir, izolasyonun belirtisidir.
func dropProxied(m map[string]string, gw string) (map[string]string, bool) {
	count := map[string]int{}
	for _, mac := range m {
		count[mac]++
	}
	out, hidden := map[string]string{}, false
	for ip, mac := range m {
		if count[mac] > 8 && ip != gw {
			hidden = true
			continue
		}
		out[ip] = mac
	}
	return out, hidden
}

func sortDevices(ds []*Device) {
	rank := map[Level]int{LevelCamera: 0, LevelSuspect: 1, LevelUnknown: 2, LevelSafe: 3}
	slices.SortStableFunc(ds, func(a, b *Device) int {
		return cmp.Or(cmp.Compare(rank[a.Level], rank[b.Level]), cmp.Compare(b.Score, a.Score),
			netip.MustParseAddr(a.IP).Compare(netip.MustParseAddr(b.IP)))
	})
}

// --- Fişi çek testi ---

// UnplugState.Phase: checking → ready → off_wait → off | not_off → on_wait → on | on_new | not_on
// Ayrıca: untestable (cihaz yanıt vermiyor), net_lost (modem de gitti).
// on_new: geri geldi ama MAC'i değişmiş, davranışından tanındı.
type UnplugState struct {
	ID      string // Device.id()
	Phase   string
	From    string // test sırasında IP değiştiyse önceki adres
	FromMAC string // MAC de değiştiyse önceki
	Rivals  string // geri gelen olabilecek birden çok cihazın adresleri
	Weak    bool   // cihaz MAC'iyle doğrulanamadı, yalnızca IP'sine bakıldı
}

var (
	pollEvery = 3 * time.Second
	offLimit  = 90 * time.Second
	onLimit   = 180 * time.Second
)

func (s *Scanner) stopUnplugLocked() {
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.unplug = UnplugState{}
	s.version++
}

func (s *Scanner) StopUnplug() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopUnplugLocked()
}

// UnplugStep: action "begin", "off" (fişi çektim) veya "on" (geri taktım).
func (s *Scanner) UnplugStep(action, id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.st.Running {
		return false
	}
	var d *Device
	gw := ""
	for _, x := range s.st.Devices {
		if x.id() == id && x.Role == "" {
			d = x
		}
		if x.Role == "gateway" {
			gw = x.IP
		}
	}
	if d == nil {
		return false
	}
	prev := s.unplug
	allowed := map[string][]string{"off": {"ready", "not_off"}, "on": {"off", "not_on"}}
	if action != "begin" && (prev.ID != id || !slices.Contains(allowed[action], prev.Phase)) {
		return false
	}
	s.stopUnplugLocked()
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	start := map[string]string{"begin": "checking", "off": "off_wait", "on": "on_wait"}[action]
	s.unplug = UnplugState{ID: id, Phase: start}
	if action != "begin" {
		s.unplug.From, s.unplug.FromMAC, s.unplug.Weak = prev.From, prev.FromMAC, prev.Weak
	}
	t := newTracker(ctx, d, s.st.Devices, s.st.Network, gw, s.log)
	go func() {
		var end string
		switch action {
		case "begin":
			end = "untestable"
			// Tek kayıp paket yüzünden vazgeçme; IP taramadan beri değişmiş de olabilir.
			if t.here() || t.here() || t.find() {
				end = "ready"
			}
		case "off":
			end = waitOff(ctx, t.here, t.find,
				func() bool { return gw == "" || alive(ctx, gw, nil) })
		case "on":
			end = "not_on"
			for from := time.Now(); time.Since(from) < onLimit && ctx.Err() == nil; sleep(ctx, pollEvery) {
				if t.back() {
					if end = "on"; t.renewed {
						end = "on_new"
					}
					break
				}
			}
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if ctx.Err() == nil {
			s.unplug.Phase, s.unplug.Weak = end, t.weak
			s.unplug.Rivals = strings.Join(t.rivals, ", ")
			if t.renewed || t.ip != d.IP {
				if s.unplug.From = d.IP; t.renewed {
					s.unplug.FromMAC = d.MAC
				}
				if i := slices.Index(s.st.Devices, d); i >= 0 {
					s.st.Devices[i] = d.moved(t.ip, t.mac)
				}
			}
			s.version++
		}
	}()
	return true
}

// waitOff, tek bir kayıp pakete aldanmamak için art arda üç sessizlik ister.
// Modem de susmuşsa sonuç anlamsızdır: ağın kendisi gitmiştir. Cihaz yalnızca
// adres değiştirmişse (elsewhere) kaybolmuş sayılmaz.
func waitOff(ctx context.Context, target, elsewhere, gateway func() bool) string {
	misses := 0
	for t := time.Now(); time.Since(t) < offLimit && ctx.Err() == nil; sleep(ctx, pollEvery) {
		if target() {
			misses = 0
			continue
		}
		if misses++; misses >= 3 {
			if !gateway() {
				return "net_lost"
			}
			if elsewhere() {
				misses = 0
				continue
			}
			return "off"
		}
	}
	return "not_off"
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
