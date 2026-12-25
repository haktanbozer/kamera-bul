//go:build !windows

package main

import (
	"os"
	"runtime"
	"strings"
	"time"
)

func systemLang() string {
	l := os.Getenv("LC_ALL") + os.Getenv("LC_MESSAGES") + os.Getenv("LANG")
	if runtime.GOOS == "darwin" {
		l = run(3*time.Second, "defaults", "read", "-g", "AppleLocale")
	}
	if strings.HasPrefix(l, "tr") {
		return "tr"
	}
	return "en"
}

func systemDark() bool {
	return runtime.GOOS == "darwin" && strings.Contains(run(3*time.Second, "defaults", "read", "-g", "AppleInterfaceStyle"), "Dark")
}

func titleBar(string, bool) {}
