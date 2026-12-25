//go:build !windows

package main

import (
	"net/netip"
	"os"
	"runtime"
	"time"
)

func gatewayOf(n Network) string {
	switch runtime.GOOS {
	case "linux":
		b, _ := os.ReadFile("/proc/net/route")
		return parseProcRoute(string(b), n.Iface)
	default:
		return parseRouteGet(run(5*time.Second, "route", "-n", "get", "-ifscope", n.Iface, "default"))
	}
}

func readARP(p netip.Prefix) map[string]string {
	if runtime.GOOS == "linux" {
		b, _ := os.ReadFile("/proc/net/arp")
		return parseARP(string(b), p)
	}
	return parseARP(run(20*time.Second, "arp", "-an"), p)
}
