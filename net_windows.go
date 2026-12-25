package main

import (
	"net/netip"
	"syscall"
	"time"
	"unsafe"
)

var iphlpapi = syscall.NewLazyDLL("iphlpapi.dll")

// ipTable, Windows'un ağ tablolarından birini ham bayt olarak okur.
func ipTable(proc string) []byte {
	p := iphlpapi.NewProc(proc)
	if p.Find() != nil {
		return nil
	}
	size := uint32(16 << 10)
	for range 5 {
		buf := make([]byte, size)
		r, _, _ := p.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), 0)
		switch syscall.Errno(r) {
		case 0:
			return buf
		case syscall.ERROR_INSUFFICIENT_BUFFER:
			size += 4 << 10 // tablo bu arada büyüyebilir
		default:
			return nil
		}
	}
	return nil
}

func readARP(p netip.Prefix) map[string]string {
	if m := parseIPNetTable(ipTable("GetIpNetTable"), p); len(m) > 0 {
		return m
	}
	return parseARP(run(20*time.Second, "arp", "-a"), p) // yedek yol
}

func gatewayOf(n Network) string { return parseForwardTable(ipTable("GetIpForwardTable"), n.prefix) }
