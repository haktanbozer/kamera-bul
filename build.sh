#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
rm -rf dist && mkdir dist
VERSION=$(cat VERSION)
# Windows simgesi, bildirimi ve sürüm bilgisi (rsrc_windows_*.syso)
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64,arm64 --file-version "$VERSION.0" --product-version "$VERSION.0"
build() { CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath -ldflags="-s -w ${4:-}" -o "$3" .; }
finish() { cp README.md README.en.md CHANGELOG.md LICENSE THIRD_PARTY_LICENSES.txt "dist/$1/"; (cd "dist/$1" && zip -qry "../$1.zip" .); }
windows() { build windows "$1" "dist/$2/KameraBul.exe" -H=windowsgui; finish "$2"; }
linux() {
  build linux "$1" "dist/$2/kamerabul"
  cp packaging/kamerabul.desktop "dist/$2/"; cp winres/icon.png "dist/$2/kamerabul.png"
  finish "$2"
}
mac() {
  local app="dist/$2/Kamera Bul.app/Contents"
  mkdir -p "$app/MacOS" "$app/Resources"
  build darwin "$1" "$app/MacOS/kamerabul"
  sed "s/@VERSION@/$VERSION/" packaging/Info.plist >"$app/Info.plist"; cp packaging/icon.icns "$app/Resources/"
  # Apple hesabı olmadan yerel (ad-hoc) imza: paketin bozulmadığını doğrular, uyarıyı kaldırmaz.
  if command -v codesign >/dev/null; then codesign --force -s - "dist/$2/Kamera Bul.app"
  elif command -v rcodesign >/dev/null; then rcodesign sign "dist/$2/Kamera Bul.app" >/dev/null 2>&1
  else echo "uyarı: rcodesign yok, Mac paketi imzasız" >&2; fi
  finish "$2"
}
windows amd64 KameraBul-Windows-Intel-ve-AMD
windows arm64 KameraBul-Windows-Snapdragon
mac arm64 KameraBul-Mac-M-serisi
mac amd64 KameraBul-Mac-Intel
linux amd64 KameraBul-Linux-Intel-ve-AMD
linux arm64 KameraBul-Linux-ARM
(cd dist && if command -v sha256sum >/dev/null; then sha256sum *.zip; else shasum -a 256 *.zip; fi > SHA256SUMS.txt)
ls -lh dist/*.zip
