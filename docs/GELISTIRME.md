# Geliştirme rehberi

## Gerekenler

Go 1.27+. C derleyicisi gerekmez: arayüz, Tcl/Tk 9'u Go içinden kullanan [modernc.org/tk9.0](https://pkg.go.dev/modernc.org/tk9.0) ile yazıldı. `build.sh` için `zip`, Linux'ta Mac paketini imzalamak için isteğe bağlı [`rcodesign`](https://github.com/indygreg/apple-platform-rs).

## Tarama nasıl işler?

1. **Ağ** (`network.go`): Özel aralıktaki bağdaştırıcılar listelenir. `/22`'den büyük ağlarda yalnızca bulunulan `/24` taranır.
2. **Keşif** (`scan.go`, `discover.go`): Her adrese küçük bir UDP paketi yollanır, yanıt veren cihazlar ARP tablosundan okunur; bu yüzden yönetici yetkisi gerekmez. Aynı anda keşif soruları sorulur.
3. **Kimlik** (`probe.go`, `claims.go`): Portlara bakılır, web başlığı, UPnP tanımı ve ağ adı okunur.
4. **Puanlama** (`score.go`): Bulgular seviyeye çevrilir.
5. **Arayüz** (`main.go`, `gui.tcl`, `i18n.go`): `main.go` durumu izler, `gui.tcl` çizer.

| Protokol | Kapı | Ne sorulur? |
|---|---|---|
| ONVIF (WS-Discovery) | UDP 3702 | Kamera var mı? |
| SSDP / UPnP | UDP 1900 | Cihaz tanımının adresi |
| mDNS / HomeKit | UDP 5353 | Hizmetler, model, HomeKit türü |
| TP-Link Tapo / Kasa | UDP 20002, 9999 | Tür ve model |
| Hikvision SADP | UDP 37020 | Yalnızca `inquiry` |
| Dahua DHIP | UDP 37810 | Yalnızca `DHDiscover.search` |
| Tuya | UDP 6666, 6667 | Soru yok, yalnızca dinlenir |
| RTSP | TCP 554, 8554 | Yalnızca `OPTIONS` |
| HTTP(S) | TCP 80, 443, 8000, 8080, 8443, 8899 | Yalnızca ana sayfa |
| NetBIOS, mDNS, modemin DNS'i | UDP 137, 5353, 53 | Cihazın adı |

## Fişi çek testi

`track.go` cihazı MAC adresinden izler; IP yalnızca son bilinen adrestir. Cihazın orada sayılması için hem yanıt vermesi hem de ARP tablosundaki MAC'in tutması gerekir, çünkü tablo gitmiş cihazları da bir süre tutar. Son adresinde yoksa ağ yeniden sorulup aynı MAC aranır. O da yoksa taramada görülmemiş, aynı kapıları açan ve aynı yanıtları veren cihaz aranır (`newcomer`, `looksLike`): bazı kameralar her açılışta yeni MAC üretir. Bu sonuç kesin sayılmaz (`on_new`); birden çok aday varsa hiçbiri seçilmez. MAC yoksa veya birden çok cihazda görünüyorsa yalnızca IP izlenir ve arayüz bunu söyler.

## Puanlama

| Bulgu | Puan |
|---|---|
| Kamera olduğunu bildiriyor (`says_camera`), ONVIF kamera | 100 |
| RTSP yanıtı, kamera modeli, Axis mDNS | 70 |
| Kamera üreticisi, kameraya benzeyen web sayfası veya ad | 50 |
| Kameraya özgü port, `_rtsp._tcp` | 40 |
| 554 açık ama yanıtsız | 25 |
| Çelişki (`conflict`) | 20 |
| Kamera da yapan üretici | 15 |
| Tuya | 10 |

70 ve üstü **kamera**, 40 ve üstü **şüpheli**. Değişmez kural: **cihazın beyanı şüpheyi artırabilir, tek başına silemez.**

## Yeni marka eklemek

1. `claims.go`: yanıtı `[]Claim` listesine çeviren bir ayrıştırıcı yaz. Bozuk veride `nil` dönmeli.
2. `discover.go`: `probes` listesine soruyu, `announcements` içine ayrıştırıcıyı ekle.
3. `sourceRank` içine kaynağı ekle.
4. `claims_test.go`: örnek yanıtla test ekle, ayrıştırıcıyı `FuzzParsers` içine koy.

Yalnızca kimlik soran, cihazın ayarını değiştirmeyen sorular kabul edilir.

## Güvenlik kuralları

- Ağdan gelen her metin `clean` süzgecinden geçer; boyutlar sınırlıdır (`maxClaims`, `maxEvents`, `io.LimitReader`).
- Tcl'e veri yalnızca `call(...)` ile, ayrı sözcükler olarak gider. Tcl metnine asla veri ekleme.
- Yerel cihazların sertifikaları kendinden imzalı olduğu için doğrulanmaz; bu bağlantılardan gizli bilgi gönderme.

## Test

```bash
go test -race ./...
go test -run xx -fuzz FuzzParsers -fuzztime 60s .
go run . --selftest      # pencereyi açar, sayfaları dolaşır, kapanır
```

CI her değişiklikte Linux, Windows ve macOS'ta testleri ve `--selftest`'i çalıştırır.

## Yayınlamak

1. `VERSION` ve `CHANGELOG.md` dosyalarını güncelle.
2. Bağımlılık değiştiyse `tools/licenses.sh` çalıştır.
3. `main` dalında CI yeşil olunca GitHub'da **Actions > Release > Run workflow** ile yayını başlat. Etiketi `VERSION` dosyasına göre kendisi oluşturur. `v1.0.0` biçiminde bir etiket göndermek de aynı işi yapar.

`release.yml` paketleri üretir, `SHA256SUMS.txt` ile birlikte yayınlar.

## Dosyalar

| Dosya | İçerik |
|---|---|
| `data/oui.tsv.gz` | MAC üretici tablosu ([oui-data](https://www.npmjs.com/package/oui-data), BSD-2-Clause) |
| `rsrc_windows_*.syso` | Windows simgesi ve sürüm bilgisi, `build.sh` üretir |
| `system_*.go`, `net_*.go` | İşletim sistemine özgü kısımlar |
| `packaging/` | Mac ve Linux paket dosyaları |
