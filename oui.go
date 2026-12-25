package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"strconv"
	"strings"
	"sync"
)

//go:embed data/oui.tsv.gz
var ouiGz []byte

var ouiTable = sync.OnceValue(func() map[string]string {
	t := map[string]string{}
	zr, err := gzip.NewReader(bytes.NewReader(ouiGz))
	if err != nil {
		return t
	}
	sc := bufio.NewScanner(zr)
	for sc.Scan() {
		if k, v, ok := strings.Cut(sc.Text(), "\t"); ok {
			t[strings.ToUpper(k)] = v
		}
	}
	return t
})

// vendorOf, MAC adresinin ilk üç baytından üretici adını bulur.
func vendorOf(mac string) string {
	h := strings.ToUpper(strings.ReplaceAll(mac, ":", ""))
	if len(h) < 6 {
		return ""
	}
	return ouiTable()[h[:6]]
}

// randomMAC, adresin üreticiye ait değil cihazın kendi ürettiği bir adres
// olup olmadığını söyler. Telefon ve bilgisayarlar gizlilik için böyle yapar.
func randomMAC(mac string) bool {
	if len(mac) < 2 {
		return false
	}
	b, err := strconv.ParseUint(mac[:2], 16, 8)
	return err == nil && b&2 != 0
}

// Asıl işi kamera olan üreticiler.
var cameraVendors = []string{
	"hikvision", "dahua", "ezviz", "reolink", "axis communications", "amcrest",
	"foscam", "vivotek", "hanwha", "uniview", "wyze", "arlo", "ring llc", "lorex",
	"swann", "xiongmai", "mobotix", "geovision", "avigilon", "imou", "meari",
	"milesight", "tiandy", "verkada", "acti corporation", "blink by amazon",
}

// Kamera da yapan, ama priz, ampul, modem gibi şeyler de yapan üreticiler.
var mixedVendors = []string{
	"tuya", "espressif", "tp-link", "xiaomi", "altobeam", "bilian", "ingenic ",
	"anker", "nest labs", "d-link", "realtek", "beken", "fn-link", "aicsemi",
	"icomm", "hi-flying", "ai-link", "netvue", "sonoff", "shelly",
}

// Telefon, bilgisayar, yazıcı, TV gibi cihazların üreticileri.
var ordinaryVendors = []string{
	"apple", "samsung electronics", "intel corporate", "hewlett packard", "hp inc",
	"canon", "epson", "brother industries", "dell", "lenovo", "lg electronics",
	"sony", "vestel", "arcelik", "roku", "sonos", "nintendo", "microsoft",
	"asustek", "huawei device", "oneplus", "oppo", "vivo mobile", "motorola mobility",
	"cisco", "ubiquiti", "mikrotik", "routerboard", "ruckus", "aruba", "zyxel",
}

func matchAny(s string, list []string) bool {
	s = strings.ToLower(s)
	for _, x := range list {
		if strings.Contains(s, x) {
			return true
		}
	}
	return false
}
