package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

// found, cihazların kendini tanıttığı yayınlardan toplanan bilgidir.
type found struct {
	onvif, ssdp string
	services    []string
	locations   []string // UPnP tanım dosyasının adresleri
	claims      []Claim
}

func (f *found) add(cs ...Claim) (fresh []Claim) {
	for _, c := range cs {
		if len(f.claims) < maxClaims && !slices.Contains(f.claims, c) {
			f.claims, fresh = append(f.claims, c), append(fresh, c)
		}
	}
	return
}

var mdnsServices = []string{
	"_rtsp._tcp", "_axis-video._tcp", "_ipp._tcp", "_printer._tcp", "_pdl-datastream._tcp",
	"_googlecast._tcp", "_airplay._tcp", "_raop._tcp", "_spotify-connect._tcp",
	"_hap._tcp", "_hap._udp", "_http._tcp", "_device-info._tcp", "_androidtvremote2._tcp", "_companion-link._tcp",
}

const mdnsGroup = "224.0.0.251:5353"

// probe, bir keşif sorusudur. Soru yoksa yalnızca dinlenir.
type probe struct {
	proto string
	dst   []string
	msgs  [][]byte
	port  int    // dinlenecek sabit kapı (0: herhangi biri)
	group string // katılınacak çoklu yayın grubu
}

func probes(p netip.Prefix) []probe {
	all := func(port string) []string { return []string{"255.255.255.255:" + port, broadcastOf(p) + ":" + port} }
	var dns [][]byte
	for _, s := range mdnsServices {
		dns = append(dns, mdnsQuery(s+".local.", dnsmessage.TypePTR))
	}
	return []probe{
		{proto: "ONVIF", dst: []string{"239.255.255.250:3702"}, msgs: [][]byte{[]byte(wsProbe())}},
		{proto: "SSDP", dst: []string{"239.255.255.250:1900"}, msgs: [][]byte{[]byte("M-SEARCH * HTTP/1.1\r\nHOST: 239.255.255.250:1900\r\nMAN: \"ssdp:discover\"\r\nMX: 2\r\nST: ssdp:all\r\n\r\n")}},
		{proto: "MDNS", dst: []string{mdnsGroup}, msgs: dns},
		{proto: "TPLINK", dst: all("20002"), msgs: [][]byte{tplinkQuery}},
		{proto: "KASA", dst: all("9999"), msgs: [][]byte{kasaQuery}},
		{proto: "SADP", dst: append(all("37020"), "239.255.255.250:37020"), msgs: [][]byte{[]byte(sadpProbe)}},
		{proto: "SADP", port: 37020, group: "239.255.255.250"}, // bazı modeller yanıtı gruba yollar
		{proto: "DHIP", dst: append(all("37810"), "239.255.255.251:37810"), msgs: [][]byte{dahuaProbe()}},
		{proto: "TUYA", port: 6666},
		{proto: "TUYA", port: 6667},
	}
}

func broadcastOf(p netip.Prefix) string {
	a := p.Masked().Addr().As4()
	for i := p.Bits(); i < 32; i++ {
		a[i/8] |= 1 << (7 - i%8)
	}
	return netip.AddrFrom4(a).String()
}

func (pr probe) open(localIP string) (*net.UDPConn, error) {
	switch {
	case pr.group != "":
		return net.ListenMulticastUDP("udp4", ifaceOf(localIP), &net.UDPAddr{IP: net.ParseIP(pr.group), Port: pr.port})
	case pr.port != 0:
		return net.ListenUDP("udp4", &net.UDPAddr{Port: pr.port})
	}
	return net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP(localIP)})
}

func ifaceOf(localIP string) *net.Interface {
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.String() == localIP {
				return &i
			}
		}
	}
	return nil
}

// announcements, "kim var?" diye sorar ve yanıtları ip'ye göre toplar.
func announcements(ctx context.Context, localIP string, p netip.Prefix, wait time.Duration, log logFunc) map[string]*found {
	type reply struct {
		ip, proto string
		data      []byte
		from      *net.UDPConn
	}
	ch := make(chan reply, 256)
	ask := func(pr probe) {
		defer func() { ch <- reply{} }()
		conn, err := pr.open(localIP)
		if err != nil {
			log(localIP, pr.proto, clean(err.Error(), 160)) // ör. kapı başka programda açık
			return
		}
		defer conn.Close()
		defer context.AfterFunc(ctx, func() { conn.Close() })() // durdurulunca okumayı kes
		if len(pr.dst) > 0 {
			log(localIP, pr.proto, "Query → "+pr.dst[len(pr.dst)-1])
			go func() {
				for range 2 { // UDP kaybolabilir, iki kez sor
					for _, dst := range pr.dst {
						to, _ := net.ResolveUDPAddr("udp4", dst)
						for _, m := range pr.msgs {
							conn.WriteToUDP(m, to)
							time.Sleep(20 * time.Millisecond)
						}
					}
					time.Sleep(wait / 3)
				}
			}()
		}
		conn.SetReadDeadline(time.Now().Add(wait))
		buf := make([]byte, 65535)
		for {
			n, from, err := conn.ReadFromUDPAddrPort(buf)
			if errors.Is(err, os.ErrDeadlineExceeded) || errors.Is(err, net.ErrClosed) {
				return
			}
			if err != nil {
				// Tek bir bozuk veya aşırı büyük paket (Windows bunu hata sayar)
				// diğer cihazları dinlemeyi bırakmamıza yol açmamalı.
				time.Sleep(5 * time.Millisecond)
				continue
			}
			if ip := from.Addr().Unmap(); p.Contains(ip) && ip.String() != localIP {
				ch <- reply{ip.String(), pr.proto, slices.Clone(buf[:n]), conn}
			}
		}
	}
	ps := probes(p)
	for _, pr := range ps {
		go ask(pr)
	}

	out, asked := map[string]*found{}, map[string]bool{}
	for open := len(ps); open > 0; {
		r := <-ch
		if r.ip == "" {
			open--
			continue
		}
		f := out[r.ip]
		if f == nil {
			f = &found{}
		}
		known := true
		var cs []Claim
		switch r.proto {
		case "ONVIF":
			t := parseWSDiscovery(string(r.data))
			if known = t != ""; known && f.onvif == "" {
				log(r.ip, "ONVIF", clean(t, 160))
			}
			f.onvif, cs = cmp.Or(t, f.onvif), onvifClaims(t)
		case "SSDP":
			if f.ssdp == "" {
				log(r.ip, "SSDP", clean(string(r.data), 160))
			}
			if len(f.ssdp) < 4096 {
				f.ssdp += string(r.data[:min(len(r.data), 1024)])
			}
			if l := ssdpLocation(r.data, r.ip); l != "" && len(f.locations) < 4 && !slices.Contains(f.locations, l) {
				f.locations = append(f.locations, l)
			}
		case "MDNS":
			m := parseMDNS(r.data)
			for _, s := range m.services {
				if !slices.Contains(f.services, s) {
					f.services = append(f.services, s)
					log(r.ip, "MDNS", s)
				}
			}
			cs = m.claims
			for _, inst := range m.instances { // ayrıntısı gelmediyse ayrıca sor
				if !asked[inst] && len(asked) < 200 {
					asked[inst] = true
					to, _ := net.ResolveUDPAddr("udp4", mdnsGroup)
					r.from.WriteToUDP(mdnsQuery(inst, dnsmessage.TypeTXT), to)
				}
			}
		case "TPLINK":
			cs = parseTPLink(r.data)
			known = cs != nil
		case "KASA":
			cs = parseKasa(r.data)
			known = cs != nil
		case "SADP":
			cs = parseSADP(r.data)
			known = cs != nil
		case "DHIP":
			cs = parseDahua(r.data)
			known = cs != nil
		case "TUYA":
			cs = parseTuya(r.data)
			known = cs != nil
		}
		if !known {
			continue
		}
		out[r.ip] = f
		if fresh := f.add(cs...); len(fresh) > 0 {
			log(r.ip, r.proto, claimText(fresh))
		}
	}
	return out
}

func claimText(cs []Claim) string {
	var s []string
	for _, c := range cs {
		s = append(s, c.Field+"="+c.Value)
	}
	return strings.Join(s, ", ")
}

// ssdpLocation yalnızca yanıtı gönderen cihazın kendi adresini kabul eder;
// böylece bir cihaz bizi başka bir yere yönlendiremez.
func ssdpLocation(b []byte, ip string) string {
	for _, l := range strings.Split(string(b), "\r\n") {
		if k, v, ok := strings.Cut(l, ":"); ok && strings.EqualFold(k, "location") {
			u, err := url.Parse(strings.TrimSpace(v))
			if err == nil && u.Scheme == "http" && u.Hostname() == ip && u.User == nil {
				return u.String()
			}
		}
	}
	return ""
}

func wsProbe() string {
	t := time.Now().UnixNano()
	id := fmt.Sprintf("%08x-%04x-4%03x-8%03x-%012x", uint32(t), uint16(t>>32), t>>8&0xfff, t>>20&0xfff, t&0xffffffffffff)
	return `<?xml version="1.0" encoding="UTF-8"?><e:Envelope xmlns:e="http://www.w3.org/2003/05/soap-envelope" xmlns:w="http://schemas.xmlsoap.org/ws/2004/08/addressing" xmlns:d="http://schemas.xmlsoap.org/ws/2005/04/discovery" xmlns:dn="http://www.onvif.org/ver10/network/wsdl"><e:Header><w:MessageID>uuid:` + id + `</w:MessageID><w:To e:mustUnderstand="true">urn:schemas-xmlsoap-org:ws:2005:04:discovery</w:To><w:Action e:mustUnderstand="true">http://schemas.xmlsoap.org/ws/2005/04/discovery/Probe</w:Action></e:Header><e:Body><d:Probe><d:Types>dn:NetworkVideoTransmitter</d:Types></d:Probe></e:Body></e:Envelope>`
}

var (
	wsTypes  = regexp.MustCompile(`(?s)<(?:[\w-]+:)?Types[^>]*>(.*?)</`)
	wsScopes = regexp.MustCompile(`(?s)<(?:[\w-]+:)?Scopes[^>]*>(.*?)</`)
)

// Windows bilgisayar ve yazıcılar da WS-Discovery konuşur; bu yüzden yalnızca
// ONVIF türü veya kapsamı bildiren yanıtlar kabul edilir.
func parseWSDiscovery(s string) string {
	if !strings.Contains(s, "ProbeMatches") {
		return ""
	}
	var parts []string
	for _, re := range []*regexp.Regexp{wsTypes, wsScopes} {
		if m := re.FindStringSubmatch(s); m != nil {
			parts = append(parts, strings.TrimSpace(m[1]))
		}
	}
	t := strings.Join(parts, " ")
	low := strings.ToLower(t)
	if strings.Contains(low, "networkvideo") || strings.Contains(low, "onvif") {
		return t
	}
	return ""
}

func mdnsQuery(name string, typ dnsmessage.Type) []byte {
	n, err := dnsmessage.NewName(name)
	if err != nil {
		return nil
	}
	m := dnsmessage.Message{Questions: []dnsmessage.Question{{
		Name: n, Type: typ,
		Class: dnsmessage.ClassINET | 1<<15, // yanıtı doğrudan bize gönder
	}}}
	b, _ := m.Pack()
	return b
}

type mdnsReply struct {
	services, instances []string
	claims              []Claim
}

// splitInstance: "Salon TV._googlecast._tcp.local." → "Salon TV", "_googlecast._tcp"
func splitInstance(full string) (inst, svc string) {
	for _, s := range mdnsServices {
		if i, ok := strings.CutSuffix(full, "."+s+".local."); ok {
			if _, after, ok := strings.Cut(i, "@"); ok { // AirPlay: "MAC@Ad"
				i = after
			}
			return i, s
		}
	}
	return "", ""
}

func parseMDNS(b []byte) (r mdnsReply) {
	var p dnsmessage.Parser
	if _, err := p.Start(b); err != nil || p.SkipAllQuestions() != nil {
		return
	}
	var rs []dnsmessage.Resource
	for {
		a, err := p.Answer()
		if err != nil {
			break
		}
		rs = append(rs, a)
	}
	if p.SkipAllAnswers() == nil && p.SkipAllAuthorities() == nil {
		for {
			a, err := p.Additional()
			if err != nil {
				break
			}
			rs = append(rs, a)
		}
	}
	detailed := map[string]bool{}
	for _, a := range rs {
		if txt, ok := a.Body.(*dnsmessage.TXTResource); ok {
			full := a.Header.Name.String()
			if inst, svc := splitInstance(full); svc != "" {
				detailed[full] = true
				r.claims = append(r.claims, txtClaims(svc, inst, txt.TXT)...)
			}
		}
	}
	for _, a := range rs {
		ptr, ok := a.Body.(*dnsmessage.PTRResource)
		if !ok {
			continue
		}
		full := ptr.PTR.String()
		inst, svc := splitInstance(full)
		if svc == "" {
			continue
		}
		r.services = append(r.services, svc)
		r.claims = append(r.claims, claim("mDNS", "name", inst)...)
		if !detailed[full] {
			r.instances = append(r.instances, full)
		}
	}
	return
}
