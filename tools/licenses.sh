#!/usr/bin/env bash
# Programın içine giren bütün üçüncü taraf bileşenlerin lisans metinlerini
# THIRD_PARTY_LICENSES.txt dosyasında toplar. go.mod değişince yeniden çalıştır.
set -euo pipefail
cd "$(dirname "$0")/.."
export LC_ALL=C
out=THIRD_PARTY_LICENSES.txt
mods=$(for t in linux/amd64 linux/arm64 windows/amd64 windows/arm64 darwin/amd64 darwin/arm64; do
  CGO_ENABLED=0 GOOS=${t%/*} GOARCH=${t#*/} go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' .
done | sort -u)
section() { printf '\n================================================================================\n%s\n================================================================================\n\n' "$1"; }
{
  echo "Kamera Bul aşağıdaki açık kaynak bileşenleri içerir."
  echo "Kamera Bul includes the following open source components."
  echo
  echo "- Go standart kütüphanesi / Go standard library"
  while read -r path ver dir; do [ -n "$path" ] && echo "- $path $ver"; done <<<"$mods"
  echo "- Tcl/Tk 9 (tk9.0 modülüyle / via the tk9.0 module)"
  echo "- oui-data (IEEE MAC üretici tablosu / vendor table)"
  section "Go"
  cat "$(go env GOROOT)/LICENSE"
  while read -r path ver dir; do
    for f in "$dir"/LICENSE* "$dir"/PATENTS "$dir"/embed/LICENSE*; do
      [ -f "$f" ] || continue
      section "$path $ver — ${f#"$dir"/}"
      cat "$f"
    done
  done <<<"$mods"
  section "oui-data (npm)"
  cat data/OUI-LICENSE.txt
} >"$out"
grep -c '^- ' "$out"
