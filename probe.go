package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"

	"golang.org/x/net/dns/dnsmessage"
)

// Kameraların kullandığı kapılar ve cihazı tanımaya yarayan birkaç yaygın kapı.
var probePorts = []int{80, 443, 554, 2020, 8000, 8080, 8443, 8554, 8899, 9100, 34567, 37777}

func hostPort(ip string, port int) string { return net.JoinHostPort(ip, strconv.Itoa(port)) }

const connectTimeout = 1200 * time.Millisecond

func identify(ip, gw string, locations []string, log logFunc) (ports []int, f facts) {
	var mu sync.Mutex
	var wg sync.WaitGroup
	note := func(cs []Claim) {
		if len(cs) == 0 {
			return
		}
		mu.Lock()
		f.Claims = append(f.Claims, cs...)
		mu.Unlock()
		log(ip, strings.ToUpper(cs[0].Source), claimText(cs))
	}
	wg.Go(func() { note(hostName(ip, gw)) })
	for _, l := range locations {
		wg.Go(func() { note(fetchUPnP(l)) })
	}
	sem := make(chan struct{}, 4) // cihazı yormamak için aynı anda en çok dört kapı
	for _, p := range probePorts {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			c, err := net.DialTimeout("tcp4", hostPort(ip, p), connectTimeout)
			if err != nil {
				return
			}
			c.Close()
			log(ip, "TCP", strconv.Itoa(p)+" open")
			var rtsp bool
			var banner string
			var web []string
			switch p {
			case 554, 8554:
				rtsp, banner = rtspOptions(ip, p)
				if rtsp {
					log(ip, "RTSP", strings.TrimSpace("OPTIONS → reply. "+banner))
				} else {
					log(ip, "RTSP", "OPTIONS → no reply")
				}
			case 80, 8080, 8000, 8899:
				web = webIdentity("http", ip, p)
			case 443, 8443:
				web = webIdentity("https", ip, p)
				note(certClaims(ip, p))
			}
			if len(web) > 0 {
				log(ip, "HTTP", "GET / → "+strings.Join(web, " | "))
			}
			mu.Lock()
			defer mu.Unlock()
			ports = append(ports, p)
			if rtsp {
				f.RTSP = true
				if banner != "" {
					f.Banner = banner
				}
			}
			for _, w := range web {
				if !strings.Contains(strings.Join(f.HTTP, "\n"), w) {
					f.HTTP = append(f.HTTP, w)
				}
			}
		})
	}
	wg.Wait()
	return
}

// rtspOptions yalnızca "hangi komutları bilirsin?" diye sorar.
// Yayın istemez, kullanıcı adı veya şifre göndermez.
func rtspOptions(ip string, port int) (bool, string) {
	addr := hostPort(ip, port)
	c, err := net.DialTimeout("tcp4", addr, connectTimeout)
	if err != nil {
		return false, ""
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	fmt.Fprintf(c, "OPTIONS rtsp://%s/ RTSP/1.0\r\nCSeq: 1\r\n\r\n", addr)
	r := bufio.NewReader(io.LimitReader(c, 8192))
	line, _ := r.ReadString('\n')
	if !strings.HasPrefix(line, "RTSP/") {
		return false, ""
	}
	for {
		l, err := r.ReadString('\n')
		if k, v, ok := strings.Cut(l, ":"); ok && strings.EqualFold(k, "server") {
			return true, clean(v, 60)
		}
		if err != nil || strings.TrimSpace(l) == "" {
			return true, ""
		}
	}
}

var titleRe = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

// Yerel cihazların sertifikaları kendinden imzalıdır; buradan yalnızca başlık
// okunur, hiçbir gizli bilgi gönderilmez.
var webClient = &http.Client{
	Timeout: 4 * time.Second,
	Transport: &http.Transport{
		TLSClientConfig:   &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS10},
		DisableKeepAlives: true,
	},
	CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 2 || r.URL.Hostname() != via[0].URL.Hostname() {
			return http.ErrUseLastResponse // başka bir adrese asla gitme
		}
		return nil
	},
}

func webIdentity(scheme, ip string, port int) []string {
	res, err := webClient.Get(fmt.Sprintf("%s://%s:%d/", scheme, ip, port))
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	var out []string
	add := func(s string) {
		if s = clean(s, 80); s != "" {
			out = append(out, s)
		}
	}
	if m := titleRe.FindSubmatch(body); m != nil {
		add(html.UnescapeString(string(m[1])))
	}
	add(res.Header.Get("Server"))
	if _, realm, ok := strings.Cut(res.Header.Get("WWW-Authenticate"), `realm="`); ok {
		realm, _, _ = strings.Cut(realm, `"`)
		add(realm)
	}
	return out
}

func clean(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if !unicode.IsPrint(r) || r == unicode.ReplacementChar {
			return -1
		}
		return r
	}, s)
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > max {
		return string(r[:max]) + "…"
	}
	return string(r)
}

// alive, cihazın şu an gerçekten yanıt verip vermediğine bakar. ARP tablosu
// eski kayıtları tuttuğu için burada kullanılamaz.
func alive(ctx context.Context, ip string, known []int) bool {
	ports := known
	if len(ports) > 3 {
		ports = ports[:3]
	}
	if len(ports) == 0 {
		ports = []int{80}
	}
	ctx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
	defer cancel()
	res := make(chan bool, len(ports)+1)
	for _, p := range ports {
		go func() {
			var d net.Dialer
			c, err := d.DialContext(ctx, "tcp4", hostPort(ip, p))
			if c != nil {
				c.Close()
			}
			res <- err == nil || refused(err)
		}()
	}
	go func() { res <- ping(ip) }()
	for range len(ports) + 1 {
		if <-res {
			return true
		}
	}
	return false
}

func refused(err error) bool {
	const wsaeConnRefused = syscall.Errno(10061)
	return errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, wsaeConnRefused)
}

func ping(ip string) bool {
	args := []string{"-n", "-c", "1", "-W", "2", ip}
	switch runtime.GOOS {
	case "windows":
		args = []string{"-n", "1", "-w", "2000", ip}
	case "darwin":
		args = []string{"-n", "-c", "1", "-W", "2000", ip}
	}
	// Çıkış koduna güvenilmez: Windows "ulaşılamıyor" yanıtını da başarı sayar.
	return strings.Contains(strings.ToLower(run(4*time.Second, "ping", args...)), "ttl=")
}

func fetchUPnP(loc string) []Claim {
	res, err := webClient.Get(loc)
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 256<<10))
	return upnpClaims(b)
}

// certClaims: sertifikalardaki adlar çoğunlukla anlamsızdır ("localhost"),
// bu yüzden yalnızca tanıdığımız bir marka veya model geçiyorsa kullanılır.
func certClaims(ip string, port int) []Claim {
	c, err := tls.DialWithDialer(&net.Dialer{Timeout: 3 * time.Second}, "tcp4", hostPort(ip, port),
		&tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS10})
	if err != nil {
		return nil
	}
	defer c.Close()
	certs := c.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return nil
	}
	return certNames(append(certs[0].Subject.Organization, certs[0].Subject.CommonName))
}

func certNames(names []string) []Claim {
	for _, n := range names {
		if matchAny(n, cameraVendors) || matchAny(n, mixedVendors) || matchAny(n, ordinaryVendors) {
			return claim("TLS", "brand", n)
		}
		if isCam(kindOf(n)) {
			return claim("TLS", "model", n)
		}
	}
	return nil
}

// hostName cihazın ağdaki adını üç yoldan sorar; ilk anlamlı yanıtı kullanır.
func hostName(ip, gw string) []Claim {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return nil
	}
	o := a.As4()
	rev := fmt.Sprintf("%d.%d.%d.%d.in-addr.arpa.", o[3], o[2], o[1], o[0])
	names := make([]string, 3)
	var wg sync.WaitGroup
	wg.Go(func() { names[0] = parsePTR(udpAsk(ip, "5353", mdnsQuery(rev, dnsmessage.TypePTR))) })
	wg.Go(func() { names[1] = parseNBSTAT(udpAsk(ip, "137", nbstatQuery())) })
	if gw != "" {
		// Yalnızca modeme sorulur; "özyineleme istenmiyor" bitiyle soru internete iletilmez.
		wg.Go(func() { names[2] = parsePTR(udpAsk(gw, "53", dnsQuery(rev))) })
	}
	wg.Wait()
	for i, src := range []string{"mDNS", "NetBIOS", "DNS"} {
		if names[i] != "" && names[i] != ip {
			return claim(src, "name", names[i])
		}
	}
	return nil
}

func dnsQuery(name string) []byte {
	n, err := dnsmessage.NewName(name)
	if err != nil {
		return nil
	}
	m := dnsmessage.Message{Header: dnsmessage.Header{ID: 0x4b42, RecursionDesired: false},
		Questions: []dnsmessage.Question{{Name: n, Type: dnsmessage.TypePTR, Class: dnsmessage.ClassINET}}}
	b, _ := m.Pack()
	return b
}

func parsePTR(b []byte) string {
	var m dnsmessage.Message
	if m.Unpack(b) != nil {
		return ""
	}
	for _, a := range m.Answers {
		if p, ok := a.Body.(*dnsmessage.PTRResource); ok {
			s := strings.TrimSuffix(p.PTR.String(), ".")
			host, _, _ := strings.Cut(s, ".") // ".local", ".home" gibi ekleri at
			return clean(host, 40)
		}
	}
	return ""
}

func udpAsk(ip, port string, q []byte) []byte {
	c, err := net.DialTimeout("udp4", net.JoinHostPort(ip, port), time.Second)
	if err != nil {
		return nil
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(1500 * time.Millisecond))
	c.Write(q)
	b := make([]byte, 4096)
	n, _ := c.Read(b)
	return b[:n]
}
