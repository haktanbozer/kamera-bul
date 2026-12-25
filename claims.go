package main

import (
	"bytes"
	"crypto/aes"
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// Claim, cihazın kendisi hakkında verdiği tek bir bilgidir. Kanıt değil
// beyandır: şüpheyi artırabilir ama tek başına silemez.
type Claim struct {
	Source string // ONVIF, UPnP, mDNS, HomeKit, TP-Link, ...
	Field  string // brand, model, name, place, type
	Value  string
}

// Aynı alanı birden çok kaynak bildirirse öndeki kazanır.
var sourceRank = []string{"Hikvision SADP", "Dahua DHIP", "TP-Link", "ONVIF", "HomeKit", "UPnP", "mDNS", "TLS", "NetBIOS", "DNS", "Tuya", "Sistem"}

func claim(source string, kv ...string) (out []Claim) {
	for i := 0; i+1 < len(kv); i += 2 {
		if v := clean(kv[i+1], 60); v != "" {
			out = append(out, Claim{source, kv[i], v})
		}
	}
	return
}

func pick(cs []Claim, field string) (best Claim) {
	rank := len(sourceRank) + 1
	for _, c := range cs {
		if c.Field != field {
			continue
		}
		r := slices.Index(sourceRank, c.Source)
		if r >= 0 && r < rank {
			best, rank = c, r
		}
	}
	return
}

// --- Model adından türe ---

var kindPatterns = []struct {
	kind string
	re   *regexp.Regexp
}{
	{"recorder", regexp.MustCompile(`(?i)\bDS-[79]\d|[NXD]VR|\bRLN\d`)},
	{"camera", regexp.MustCompile(`(?i)\bDS-2[A-Z]{2}|\bIPC[-_]|\bRLC-\d|\bCS-[CH]\d|\b(ip|web|net)?cam(era)?\b|doorbell|\bTapo[ _]T?C\d{2,3}`)},
	{"plug", regexp.MustCompile(`(?i)\bplug\b|\bTapo[ _]P\d{3}|\bHS1\d\d\b`)},
	{"bulb", regexp.MustCompile(`(?i)\bbulb\b|\bTapo[ _]L\d{3}|\bKL\d{3}\b`)},
	{"phone", regexp.MustCompile(`(?i)iphone|ipad|galaxy|android|redmi|\bpixel\b`)},
	{"computer", regexp.MustCompile(`(?i)laptop|desktop-|macbook|\bimac|\bmac(mini|pro|studio)|-pc$|^pc-`)},
	{"media", regexp.MustCompile(`(?i)\btv\b|appletv|chromecast|bravia|\broku\b|homepod|soundbar`)},
}

func kindOf(s string) string {
	for _, p := range kindPatterns {
		if p.re.MatchString(s) {
			return p.kind
		}
	}
	return ""
}

func isCam(kind string) bool { return kind == "camera" || kind == "recorder" }

// --- ONVIF kapsamları: onvif://www.onvif.org/hardware/DS-2CD2042 ---

var onvifScope = regexp.MustCompile(`onvif://www\.onvif\.org/(name|hardware|location|manufacturer|mfr)/(\S+)`)

func onvifClaims(scopes string) (out []Claim) {
	field := map[string]string{"name": "name", "hardware": "model", "location": "place", "manufacturer": "brand", "mfr": "brand"}
	for _, m := range onvifScope.FindAllStringSubmatch(scopes, -1) {
		v, err := url.PathUnescape(m[2])
		if err != nil || strings.HasPrefix(v, "country/") {
			continue // fabrika ayarı: "country/china"
		}
		out = append(out, claim("ONVIF", field[m[1]], strings.TrimPrefix(v, "city/"))...)
	}
	return
}

// --- UPnP tanım dosyası ---

func upnpClaims(b []byte) (out []Claim) {
	seen := map[string]string{}
	dec := xml.NewDecoder(bytes.NewReader(b))
	dec.CharsetReader = nil
	for tag := ""; ; {
		t, err := dec.Token()
		if err != nil {
			break
		}
		switch t := t.(type) {
		case xml.StartElement:
			tag = t.Name.Local
		case xml.EndElement:
			tag = ""
		case xml.CharData:
			if v := strings.TrimSpace(string(t)); v != "" && seen[tag] == "" { // ilki ana cihazdır
				seen[tag] = v
			}
		}
	}
	model := seen["modelName"]
	if n := seen["modelNumber"]; n != "" && len(n) > 2 && !strings.Contains(model, n) {
		model += " " + n
	}
	kind := ""
	for sub, k := range map[string]string{"MediaRenderer": "media", "InternetGatewayDevice": "router", "Printer": "printer", "DigitalSecurityCamera": "camera", "dial:": "media"} {
		if strings.Contains(seen["deviceType"], sub) {
			kind = k
		}
	}
	return claim("UPnP", "brand", seen["manufacturer"], "model", model, "name", seen["friendlyName"], "type", kind)
}

// --- mDNS TXT kayıtları ---

// HomeKit tür numaraları (hap-nodejs Categories).
var homekitKinds = map[string]string{"5": "bulb", "7": "plug", "8": "plug", "17": "camera", "18": "camera", "24": "media", "25": "media", "26": "media", "31": "media", "33": "router", "34": "media", "35": "media", "36": "media"}

func txtClaims(service, instance string, txt []string) []Claim {
	kv := map[string]string{}
	for _, s := range txt {
		if k, v, ok := strings.Cut(s, "="); ok {
			kv[strings.ToLower(k)] = v
		}
	}
	switch service {
	case "_hap._tcp", "_hap._udp":
		return claim("HomeKit", "model", kv["md"], "name", instance, "type", homekitKinds[kv["ci"]])
	case "_googlecast._tcp":
		return claim("mDNS", "model", kv["md"], "name", kv["fn"], "type", "media")
	case "_ipp._tcp", "_printer._tcp", "_pdl-datastream._tcp":
		return claim("mDNS", "brand", kv["usb_mfg"], "model", kv["ty"], "place", kv["note"], "type", "printer")
	case "_airplay._tcp", "_raop._tcp", "_device-info._tcp":
		m := kv["model"]
		if m == "" {
			m = kv["am"]
		}
		return claim("mDNS", "model", m)
	}
	return nil
}

// --- TP-Link (Kasa ve Tapo) ---

var (
	tplinkQuery, _  = hex.DecodeString("020000010000000000000000463cb5d3") // UDP 20002
	kasaQuery       = kasaXOR([]byte(`{"system":{"get_sysinfo":{}}}`), true)
	tplinkTypeKinds = []struct{ sub, kind string }{
		{"IPCAMERA", "camera"}, {"DOORBELL", "camera"}, {"PLUG", "plug"}, {"SWITCH", "plug"}, {"BULB", "bulb"}, {"WIFISYSTEM", "router"},
	}
)

// kasaXOR eski Kasa cihazlarının herkesçe bilinen basit karıştırmasıdır.
func kasaXOR(in []byte, encrypt bool) []byte {
	out, key := make([]byte, len(in)), byte(171)
	for i, c := range in {
		out[i] = c ^ key
		if key = c; encrypt {
			key = out[i]
		}
	}
	return out
}

func tplinkClaims(typ, model, alias string) []Claim {
	kind := ""
	for _, k := range tplinkTypeKinds {
		if strings.Contains(strings.ToUpper(typ), k.sub) {
			kind = k.kind
			break
		}
	}
	brand := "TP-Link"
	if u := strings.ToUpper(typ); strings.Contains(u, "TAPO") || strings.HasPrefix(u, "SMART.IPCAMERA") {
		brand = "TP-Link Tapo"
	}
	model, _, _ = strings.Cut(model, "(") // "C200(EU)"
	if typ == "" && model == "" {
		return nil
	}
	return claim("TP-Link", "brand", brand, "model", model, "name", alias, "type", kind)
}

func parseTPLink(b []byte) []Claim {
	var r struct {
		Result struct {
			Type  string `json:"device_type"`
			Model string `json:"device_model"`
		}
	}
	if len(b) < 17 || json.Unmarshal(b[16:], &r) != nil {
		return nil
	}
	return tplinkClaims(r.Result.Type, r.Result.Model, "")
}

func parseKasa(b []byte) []Claim {
	type info struct {
		Type, Model, Alias string
		MicType            string `json:"mic_type"`
	}
	var r struct {
		System struct {
			Info struct {
				info
				System *info // eski kameralarda bir kat daha içeride
			} `json:"get_sysinfo"`
		}
	}
	if json.Unmarshal(kasaXOR(b, false), &r) != nil {
		return nil
	}
	i := r.System.Info.info
	if n := r.System.Info.System; n != nil {
		i = *n
	}
	if i.Type == "" {
		i.Type = i.MicType
	}
	return tplinkClaims(i.Type, i.Model, i.Alias)
}

// --- Hikvision SADP ---

const sadpProbe = `<?xml version="1.0" encoding="utf-8"?><Probe><Uuid>13A888A9-F1B1-4020-AE9F-05607682D23B</Uuid><Types>inquiry</Types></Probe>`

func parseSADP(b []byte) []Claim {
	var r struct {
		XMLName xml.Name
		Desc    string `xml:"DeviceDescription"`
		OEM     string `xml:"OEMInfo"`
		SN      string `xml:"DeviceSN"`
	}
	if xml.Unmarshal(b, &r) != nil || r.XMLName.Local != "ProbeMatch" || r.Desc+r.SN == "" {
		return nil
	}
	model := r.Desc
	if model == "" {
		model = r.SN
	}
	kind := "camera"
	if k := kindOf(model); k == "recorder" {
		kind = k
	}
	brand := "Hikvision"
	if r.OEM != "" && r.OEM != "N/A" {
		brand = r.OEM
	}
	return claim("Hikvision SADP", "brand", brand, "model", model, "type", kind)
}

// --- Dahua DHIP ---

func dahuaProbe() []byte {
	body := []byte(`{"method":"DHDiscover.search","params":{"mac":"","uni":1}}`)
	h := append([]byte{0x20, 0, 0, 0}, "DHIP"...)
	h = append(h, make([]byte, 24)...)
	binary.LittleEndian.PutUint32(h[16:], uint32(len(body)))
	binary.LittleEndian.PutUint32(h[24:], uint32(len(body)))
	return append(h, body...)
}

func parseDahua(b []byte) []Claim {
	if len(b) < 33 || !bytes.Equal(b[4:8], []byte("DHIP")) {
		return nil
	}
	var r struct {
		Params struct {
			Info struct {
				DeviceType, DeviceClass, MachineName, Vendor string
			} `json:"deviceInfo"`
		}
	}
	if json.Unmarshal(bytes.Trim(b[32:], "\x00\r\n "), &r) != nil {
		return nil
	}
	i := r.Params.Info
	kind := "camera"
	if kindOf(i.DeviceClass) == "recorder" || kindOf(i.DeviceType) == "recorder" {
		kind = "recorder"
	}
	brand := i.Vendor
	if brand == "" || strings.EqualFold(brand, "General") || strings.EqualFold(brand, "Private") {
		brand = "Dahua"
	}
	return claim("Dahua DHIP", "brand", brand, "model", i.DeviceType, "name", i.MachineName, "type", kind)
}

// --- Tuya: cihazlar kendiliğinden yayın yapar, biz yalnızca dinleriz ---

func parseTuya(b []byte) []Claim {
	body := b
	if len(b) > 28 && binary.BigEndian.Uint32(b) == 0x55AA {
		body = b[20 : len(b)-8] // önek, sıra, komut, uzunluk, dönüş kodu … crc, sonek
		if body[0] != '{' && len(body)%16 != 0 {
			body = b[16 : len(b)-8]
		}
	}
	if len(body) > 0 && body[0] != '{' {
		if len(body)%16 != 0 {
			return nil
		}
		key := md5.Sum([]byte("yGAdlopoPVldABfn")) // bütün Tuya cihazlarında aynı, herkesçe bilinen anahtar
		c, _ := aes.NewCipher(key[:])
		plain := make([]byte, len(body))
		for i := 0; i < len(body); i += 16 {
			c.Decrypt(plain[i:], body[i:i+16])
		}
		if pad := int(plain[len(plain)-1]); pad >= 1 && pad <= 16 {
			plain = plain[:len(plain)-pad]
		}
		body = plain
	}
	var r struct{ GwID, ProductKey string }
	if json.Unmarshal(body, &r) != nil || r.GwID == "" {
		return nil
	}
	return claim("Tuya", "brand", "Tuya") // tür bildirmiyor: priz de olabilir, kamera da
}

// --- Cihazın ağdaki adı (NetBIOS) ---

func nbstatQuery() []byte {
	q := []byte{0x4b, 0x42, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0x20, 'C', 'K'}
	q = append(q, bytes.Repeat([]byte{'A'}, 30)...)
	return append(q, 0, 0, 0x21, 0, 1)
}

func parseNBSTAT(b []byte) string {
	const names = 12 + 34 + 10 // başlık, ad, tür+sınıf+ttl+uzunluk
	if len(b) <= names {
		return ""
	}
	n, b := int(b[names]), b[names+1:]
	for ; n > 0 && len(b) >= 18; n, b = n-1, b[18:] {
		if group := b[16]&0x80 != 0; b[15] == 0 && !group {
			return clean(strings.TrimRight(string(b[:15]), " \x00"), 30)
		}
	}
	return ""
}
