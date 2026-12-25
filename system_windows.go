package main

import (
	"strconv"
	"syscall"
	"unsafe"
)

// systemLang: Windows arayüzü Türkçe ise Türkçe, değilse İngilizce.
func systemLang() string {
	id, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	if id&0x3ff == 0x1f {
		return "tr"
	}
	return "en"
}

// systemDark: Windows'ta uygulamalar için koyu tema seçili mi?
func systemDark() bool {
	key, _ := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`)
	val, _ := syscall.UTF16PtrFromString("AppsUseLightTheme")
	const currentUser, dwordOnly = 0x80000001, 0x10
	light, size := uint32(1), uint32(4)
	syscall.NewLazyDLL("advapi32.dll").NewProc("RegGetValueW").Call(currentUser, uintptr(unsafe.Pointer(key)),
		uintptr(unsafe.Pointer(val)), dwordOnly, 0, uintptr(unsafe.Pointer(&light)), uintptr(unsafe.Pointer(&size)))
	return light == 0
}

// titleBar, Windows başlık çubuğunu temaya uydurur. Desteklenmiyorsa bir şey olmaz.
func titleBar(hwnd string, dark bool) {
	h, err := strconv.ParseUint(hwnd, 0, 64)
	if err != nil {
		return
	}
	const immersiveDarkMode = 20
	v := uint32(0)
	if dark {
		v = 1
	}
	if p := syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute"); p.Find() == nil {
		p.Call(uintptr(h), immersiveDarkMode, uintptr(unsafe.Pointer(&v)), 4)
	}
}
