package main

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

type Network struct {
	Iface   string
	IP      string
	Range   string // taranacak aralık
	Partial bool   // ağ büyük, yalnızca bir kısmı taranacak
	Default bool

	prefix netip.Prefix
	mac    string
}

// Bundan büyük ağlarda (oteller) yalnızca bulunduğumuz /24 taranır.
const maxPrefix = 22

var cgnat = netip.MustParsePrefix("100.64.0.0/10")

func listNetworks() ([]Network, error) {
	ifs, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	def := defaultLocalIP()
	out := []Network{}
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 || len(i.HardwareAddr) != 6 {
			continue // MAC adresi olmayanlar genelde VPN tünelidir
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			p, err := netip.ParsePrefix(a.String())
			if err != nil || !p.Addr().Is4() || p.Bits() > 30 {
				continue
			}
			if !p.Addr().IsPrivate() && !cgnat.Contains(p.Addr()) {
				continue // internete açık adres aralıkları asla taranmaz
			}
			n := Network{Iface: i.Name, IP: p.Addr().String(), mac: i.HardwareAddr.String(), prefix: p.Masked()}
			if p.Bits() < maxPrefix {
				n.prefix, n.Partial = netip.PrefixFrom(p.Addr(), 24).Masked(), true
			}
			n.Range = n.prefix.String()
			n.Default = n.IP == def
			out = append(out, n)
		}
	}
	return out, nil
}

// defaultLocalIP internete çıkarken kullanılan yerel adresi bulur.
// UDP "bağlantısı" yalnızca yönlendirme tablosuna bakar, paket göndermez.
func defaultLocalIP() string {
	c, err := net.Dial("udp4", "192.0.2.1:9")
	if err != nil {
		return ""
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).IP.String()
}

// refind, listelendikten sonra ağ değişmiş olabileceği için bağdaştırıcının
// güncel adresini bulur. Eski adresle taramak "cihaz yok" gibi yanıltıcı bir sonuç verirdi.
func refind(old Network, now []Network) (Network, bool) {
	for _, n := range now {
		if n.Iface == old.Iface && n.Range == old.Range {
			return n, true
		}
	}
	return Network{}, false
}

func hostsIn(p netip.Prefix) []string {
	var out []string
	for a := p.Addr().Next(); p.Contains(a) && p.Contains(a.Next()); a = a.Next() {
		out = append(out, a.String())
	}
	return out
}

func run(timeout time.Duration, name string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	hideWindow(cmd)
	out, _ := cmd.Output()
	return string(out)
}

func parseProcRoute(s, iface string) string {
	for _, l := range strings.Split(s, "\n") {
		f := strings.Fields(l)
		if len(f) < 8 || f[0] != iface || f[1] != "00000000" {
			continue
		}
		if ip, err := hexLE(f[2]); err == nil && ip != "0.0.0.0" {
			return ip
		}
	}
	return ""
}

func hexLE(s string) (string, error) {
	if len(s) != 8 {
		return "", errors.New("bad address")
	}
	var v uint32
	for _, c := range []byte(s) {
		i := strings.IndexByte("0123456789ABCDEF", c)
		if i < 0 {
			return "", errors.New("bad address")
		}
		v = v<<4 | uint32(i)
	}
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	return netip.AddrFrom4(b).String(), nil
}

func parseRouteGet(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(l), ":"); ok && k == "gateway" {
			if a, err := netip.ParseAddr(strings.TrimSpace(v)); err == nil {
				return a.String()
			}
		}
	}
	return ""
}

var arpLine = regexp.MustCompile(`(?i)\b(\d{1,3}(?:\.\d{1,3}){3})\b.*?\b([0-9a-f]{1,2}(?:[:-][0-9a-f]{1,2}){5})\b`)

// parseARP, üç işletim sisteminin çıktısını da okur.
func parseARP(s string, p netip.Prefix) map[string]string {
	out := map[string]string{}
	for _, l := range strings.Split(s, "\n") {
		m := arpLine.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		a, err := netip.ParseAddr(m[1])
		if err != nil || !p.Contains(a) {
			continue
		}
		mac := normMAC(m[2])
		if !realMAC(mac) {
			continue
		}
		out[a.String()] = mac
	}
	return out
}

func normMAC(s string) string {
	parts := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return r == ':' || r == '-' })
	for i, x := range parts {
		if len(x) == 1 {
			parts[i] = "0" + x
		}
	}
	return strings.Join(parts, ":")
}

// poke, işletim sisteminin adresi ağda sormasını sağlayan tek bir paket yollar.
// Yanıtı ARP tablosundan okuruz; böylece yönetici yetkisi gerekmez.
func poke(ip string) {
	if c, err := net.Dial("udp4", net.JoinHostPort(ip, "9")); err == nil {
		c.Write([]byte{0})
		c.Close()
	}
}
