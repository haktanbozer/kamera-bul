package main

import (
	"encoding/binary"
	"net"
	"net/netip"
)

// Windows tablolarının çözümü. Her sistemde test edilebilsin diye ayrı dosyada.

func rows(b []byte, size int) (out [][]byte) {
	if len(b) < 4 {
		return
	}
	n := int(binary.LittleEndian.Uint32(b))
	for b = b[4:]; n > 0 && len(b) >= size; n-- {
		out = append(out, b[:size])
		b = b[size:]
	}
	return
}

func addr4(b []byte) netip.Addr { return netip.AddrFrom4([4]byte(b[:4])) }

// MIB_IPNETROW: arayüz, MAC uzunluğu, MAC[8], IP, tür
func parseIPNetTable(b []byte, p netip.Prefix) map[string]string {
	out := map[string]string{}
	for _, r := range rows(b, 24) {
		const invalid = 2
		ip, mac := addr4(r[16:]), net.HardwareAddr(r[8:14]).String()
		if binary.LittleEndian.Uint32(r[4:]) == 6 && binary.LittleEndian.Uint32(r[20:]) != invalid && p.Contains(ip) && realMAC(mac) {
			out[ip.String()] = mac
		}
	}
	return out
}

// MIB_IPFORWARDROW: hedef, maske, ilke, sonraki durak, ... (14 DWORD)
func parseForwardTable(b []byte, p netip.Prefix) string {
	for _, r := range rows(b, 56) {
		if gw := addr4(r[12:]); addr4(r).IsUnspecified() && addr4(r[4:]).IsUnspecified() && p.Contains(gw) {
			return gw.String()
		}
	}
	return ""
}

func realMAC(m string) bool { return m != "00:00:00:00:00:00" && m != "ff:ff:ff:ff:ff:ff" }
