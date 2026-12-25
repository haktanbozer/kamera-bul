package main

import (
	"slices"
	"strconv"
	"strings"
)

type Level string

const (
	LevelCamera  Level = "camera"  // büyük ihtimalle kamera
	LevelSuspect Level = "suspect" // şüpheli
	LevelUnknown Level = "unknown" // ne olduğu anlaşılamadı
	LevelSafe    Level = "safe"    // kamera belirtisi yok, tanıdık cihaz
)

// Evidence, arayüzün kullanıcının dilinde cümleye çevirdiği bir bulgudur.
type Evidence struct {
	Code   string
	Detail string
}

type Device struct {
	IP       string
	MAC      string
	Vendor   string
	Name     string
	Brand    string
	Model    string
	Info     []Claim // panelde kaynağıyla gösterilen marka, model, ad, yer
	Sure     string  // high, medium, low
	Role     string  // self, gateway
	Kind     string  // camera, recorder, printer, media, phone, computer, router, plug, bulb, other
	Level    Level
	Score    int
	Evidence []Evidence
	Ports    []int

	firstIP string // taramadaki adresi; yalnızca sonradan değiştiyse dolu
	facts   facts
}

// facts, ağdan toplanan ham bilgidir. Puanlama yalnızca buna bakar.
type facts struct {
	OnvifTypes string   // WS-Discovery yanıtındaki tür ve kapsamlar
	RTSP       bool     // RTSP protokolüyle yanıt verdi
	Banner     string   // RTSP Server başlığı
	HTTP       []string // sayfa başlığı, Server ve realm değerleri
	Services   []string // mDNS hizmetleri
	SSDP       string
	Claims     []Claim // cihazın kendisi hakkında söyledikleri
	locations  []string
}

const (
	cameraThreshold  = 70
	suspectThreshold = 40
)

var cameraWords = []string{
	"ip camera", "ipcam", "ip cam", "network camera", "netcam", "webcam", "web camera",
	"netsurveillance", "dnvrs-webs", "app-webs", "hikvision", "dahua", "reolink",
	"foscam", "amcrest", "vivotek", "mobotix", "onvif", "go2rtc", "surveillance",
}

func evaluate(d *Device) {
	f := d.facts
	d.Score, d.Evidence, d.Kind = 0, []Evidence{}, "other"
	add := func(points int, code, detail string) {
		d.Score += points
		d.Evidence = append(d.Evidence, Evidence{code, detail})
	}
	d.Info = nil
	take := func(field string) string {
		c := pick(f.Claims, field)
		if c.Value != "" {
			d.Info = append(d.Info, c)
		}
		return c.Value
	}
	d.Brand, d.Model, d.Name = take("brand"), take("model"), take("name")
	take("place")
	has := func(p int) bool { return slices.Contains(d.Ports, p) }
	http := strings.Join(f.HTTP, " | ")
	all := strings.ToLower(http + " " + f.OnvifTypes + " " + f.Banner + " " + d.Name + " " + d.Model)

	// --- Kamera belirtileri ---
	onvif := strings.ToLower(f.OnvifTypes)
	switch {
	case strings.Contains(onvif, "networkvideotransmitter") || strings.Contains(onvif, "networkvideostorage"):
		add(100, "onvif", clean(f.OnvifTypes, 80))
	case strings.Contains(onvif, "onvif"):
		add(80, "onvif", clean(f.OnvifTypes, 80))
	}
	// Tür: önce açıkça söylediği, sonra modeli, en son adı.
	said := pick(f.Claims, "type")
	for _, cl := range f.Claims { // kaynaklar çelişirse kamera diyen kazanır
		if cl.Field == "type" && isCam(cl.Value) {
			said = cl
			break
		}
	}
	model := strings.TrimSpace(d.Brand + " " + d.Model)
	switch {
	case isCam(said.Value):
		add(100, "says_camera", strings.TrimSpace(said.Source+": "+model))
	case isCam(kindOf(model)):
		add(70, "model_camera", model)
	case isCam(kindOf(d.Name)):
		add(50, "name_camera", d.Name)
	}
	if pick(f.Claims, "brand").Source == "Tuya" {
		add(10, "tuya", "")
	}
	if f.RTSP {
		add(70, "rtsp", f.Banner)
	} else if has(554) || has(8554) {
		add(25, "rtsp_port", "")
	}
	isCamVendor := matchAny(d.Vendor, cameraVendors)
	if isCamVendor {
		add(50, "cam_vendor", d.Vendor)
	}
	if matchAny(http, cameraWords) {
		add(50, "web_page", http)
	}
	if slices.Contains(f.Services, "_axis-video._tcp") {
		add(70, "mdns_camera", "_axis-video._tcp")
	} else if slices.Contains(f.Services, "_rtsp._tcp") {
		add(40, "mdns_camera", "_rtsp._tcp")
	}
	for _, p := range []int{37777, 34567} {
		if has(p) {
			add(40, "cam_port", strconv.Itoa(p))
		}
	}
	if has(8000) && isCamVendor {
		add(20, "cam_port", "8000")
	}
	if has(2020) && matchAny(d.Vendor, []string{"tp-link"}) {
		add(40, "cam_port", "2020")
	}
	mixed := matchAny(d.Vendor, mixedVendors)
	if mixed {
		add(15, "mixed_vendor", d.Vendor)
	}

	recorder := said.Value == "recorder" || kindOf(model) == "recorder"
	for _, w := range strings.FieldsFunc(all, func(r rune) bool {
		return !(r >= 'a' && r <= 'z')
	}) {
		recorder = recorder || w == "nvr" || w == "dvr" || w == "networkvideostorage"
	}

	// --- Tanıdık cihaz belirtileri: puanı düşürmez, yalnızca türü belirler ---
	ssdp := strings.ToLower(f.SSDP)
	svc := func(names ...string) bool {
		return slices.ContainsFunc(names, func(n string) bool { return slices.Contains(f.Services, n) })
	}
	familiar := false
	mark := func(kind, code, detail string) {
		if !familiar {
			d.Kind, familiar = kind, true
			add(0, code, detail)
		}
	}
	switch {
	case d.Role == "self":
		mark("computer", "self", "")
	case d.Role == "gateway":
		mark("router", "gateway", "")
	case said.Value != "" && !isCam(said.Value):
		mark(said.Value, "says_kind", strings.TrimSpace(said.Source+": "+model))
	case has(9100) || svc("_ipp._tcp", "_printer._tcp", "_pdl-datastream._tcp"):
		mark("printer", "printer", "")
	case svc("_googlecast._tcp", "_airplay._tcp", "_raop._tcp", "_spotify-connect._tcp") || strings.Contains(ssdp, "mediarenderer") || strings.Contains(ssdp, "dial-multiscreen"):
		mark("media", "media", "")
	case kindOf(model) != "" && !isCam(kindOf(model)):
		mark(kindOf(model), "says_kind", model)
	case kindOf(d.Name) != "" && !isCam(kindOf(d.Name)):
		mark(kindOf(d.Name), "says_name", d.Name)
	case !mixed && matchAny(d.Vendor, ordinaryVendors):
		mark("other", "ordinary_vendor", d.Vendor)
	case randomMAC(d.MAC) && len(d.Ports) == 0 && d.Score == 0:
		mark("phone", "random_mac", "")
	}

	// "Ben prizim" diyen cihazda görüntü yayını kapısı ne arıyor?
	if familiar && d.Role == "" && (f.RTSP || has(554) || has(8554) || has(34567) || has(37777)) {
		add(20, "conflict", "")
		n := len(d.Evidence) - 1 // en önemli bulgu bu, başa al
		d.Evidence = slices.Insert(d.Evidence[:n:n], 0, d.Evidence[n])
	}

	switch {
	case d.Role == "self":
		d.Level = LevelSafe
	case d.Score >= cameraThreshold:
		d.Level, d.Kind = LevelCamera, "camera"
	case d.Score >= suspectThreshold:
		d.Level = LevelSuspect
	case familiar && d.Score < 25:
		d.Level = LevelSafe
	default:
		d.Level = LevelUnknown
		if d.Score == 0 {
			add(0, "no_info", d.Vendor)
		}
	}
	if recorder && (d.Level == LevelCamera || d.Level == LevelSuspect) {
		d.Level, d.Kind = LevelCamera, "recorder"
	}
	if d.Level == LevelSuspect && !familiar {
		d.Kind = "suspect"
	}
	d.Sure = sureness(d)
}

// basisOf bir bulgunun dayanağını söyler: cihazın kendi beyanı (said),
// gözlediğimiz davranışı (seen) veya üreticisinden yaptığımız tahmin (guess).
func basisOf(e Evidence) string {
	switch e.Code {
	case "rtsp", "rtsp_port", "cam_port", "conflict", "self", "gateway":
		return "seen"
	case "cam_vendor", "mixed_vendor", "ordinary_vendor", "random_mac", "no_info":
		return "guess"
	}
	return "said"
}

func sureness(d *Device) string {
	if d.Role != "" {
		return "high"
	}
	strong, onlyGuess := false, true
	for _, e := range d.Evidence {
		strong = strong || e.Code == "onvif" || e.Code == "rtsp" || e.Code == "says_camera"
		onlyGuess = onlyGuess && basisOf(e) == "guess"
	}
	switch {
	case d.Level == LevelUnknown || onlyGuess:
		return "low"
	case d.Level == LevelCamera && strong:
		return "high"
	}
	return "medium" // beyan tek başına "kesin temiz" demek değildir
}

type Outcome string

const (
	OutcomeCamera  Outcome = "camera"
	OutcomeUnsure  Outcome = "unsure"
	OutcomeNone    Outcome = "none"
	OutcomeBlocked Outcome = "blocked"
)

// outcomeOf bütün taramayı tek sonuca indirir. "blocked", kendimiz ve modem
// dışında kimseyi göremediğimiz anlamına gelir; bu "temiz" demek değildir.
func outcomeOf(ds []*Device) Outcome {
	others, unsure := 0, false
	for _, d := range ds {
		if d.Level == LevelCamera {
			return OutcomeCamera
		}
		if d.Role == "" {
			others++
		}
		if d.Level == LevelSuspect || d.Level == LevelUnknown {
			unsure = true
		}
	}
	switch {
	case others == 0:
		return OutcomeBlocked
	case unsure:
		return OutcomeUnsure
	}
	return OutcomeNone
}
