# Kamera Bul

*[English](README.en.md)*

Otelde, Airbnb'de veya apartta **bağlı olduğun ağda kamera var mı** diye bakan masaüstü uygulaması. Şüpheli cihazları nedenini açıklayarak gösterir ve odadaki yerini bulmana yardım eder. Windows, macOS ve Linux'ta kurulumsuz çalışır.

![Tarama sonucu](docs/img/sonuc.png)
*Ekran görüntüleri örnek cihazlardan oluşan bir test ağından alınmıştır.*

> **Önemli:** Ağda kamera görünmemesi, odada kamera olmadığını **kanıtlamaz**. Hafıza kartına kaydeden, SIM kartlı veya başka bir ağdaki kameralar bulunamaz. Bu yüzden uygulamada elle kontrol listesi de var.

## İndir

[**Son sürümü indir**](../../releases/latest)

| Bilgisayarın | İndireceğin dosya |
|---|---|
| Windows 10/11, Intel veya AMD işlemci (çoğu bilgisayar) | `KameraBul-Windows-Intel-ve-AMD.zip` |
| Windows 11, Snapdragon işlemci | `KameraBul-Windows-Snapdragon.zip` |
| Mac, M1 ve sonrası (macOS 13+) | `KameraBul-Mac-M-serisi.zip` |
| Mac, Intel (macOS 13+) | `KameraBul-Mac-Intel.zip` |
| Linux, Intel veya AMD | `KameraBul-Linux-Intel-ve-AMD.zip` |
| Linux, ARM 64 bit | `KameraBul-Linux-ARM.zip` |

### İlk açılış

Paketler ücretli bir geliştirici sertifikasıyla imzalı olmadığı için işletim sistemi ilk seferde uyarır.

- **Windows:** Zip'e sağ tıkla, **Tümünü ayıkla** de, `KameraBul.exe` dosyasını aç. Uyarı çıkarsa **Ek bilgi > Yine de çalıştır**. Güvenlik duvarı sorarsa izin ver, yoksa bazı cihazlar tanınmayabilir.
- **macOS:** `Kamera Bul` uygulamasını Uygulamalar klasörüne taşıyıp aç. Engellenirse **Sistem Ayarları > Gizlilik ve Güvenlik** bölümünden izin ver. "Yerel ağ" izni sorulursa onayla.
- **Linux:** Zip'i çıkarıp `./kamerabul` çalıştır. Masaüstü ortamı gerekir.

İndirdiğin dosyanın bozulmadığını `SHA256SUMS.txt` ile kontrol edebilirsin.

## Kullanım rehberi

### 1. Tara

Kaldığın yerin Wi-Fi ağına bağlan, VPN açıksa kapat. Uygulamada doğru ağın seçili olduğuna bakıp **Taramayı başlat**'a bas. Ev ağında yaklaşık 10 saniye, kalabalık ağda birkaç dakika sürebilir. Yalnızca taramaya izinli olduğun ağlarda kullan.

### 2. Sonucu oku

| Sonuç | Anlamı | Ne yapmalı? |
|---|---|---|
| **Büyük ihtimalle kamera** | Kamera olduğunu söylüyor veya kamera gibi davranıyor | Yerini bul |
| **Şüpheli** | Bazı belirtiler var ya da söylediğiyle davranışı çelişiyor | Yerini bul |
| **Anlayamadık** | Akıllı priz de olabilir, kamera da | Tanıyorsan **Bu benim** de, tanımıyorsan ara |
| **Kamera belirtisi yok** | Tanıdık bir cihaz gibi görünüyor | Senin değilse odada gözünle doğrula |
| **Ağda sağlıklı tarama yapılamadı** | Ağ, misafirlerin cihazlarını birbirinden gizliyor | Odayı elle kontrol et |

Bir cihazı seçince sağda her bulgunun sade açıklamasını, teknik karşılığını ve dayanağını görürsün: *cihaz kendisi söyledi*, *davranışından gördük* veya *tahmin*.

Kamera çıkması "odanda" demek değildir: girişteki yasal güvenlik kamerası veya komşunun cihazı da olabilir.

### 3. Yerini bul: fişi çek testi

![Fişi çek testi](docs/img/fis-testi.png)

Cihazı seç, **Yerini bul**'a bas. Odada şüphelendiğin şeyin fişini çekersin, uygulama o cihazın ağdan kaybolup kaybolmadığını söyler. Geri takınca o da geri gelirse aradığın cihaz odur. Modemin fişini çekme. Pilli cihazlarda işe yaramaz.

Modem cihaza her seferinde başka bir IP verse de sorun olmaz: uygulama cihazı MAC adresinden tanır. Bazı ucuz kameralar her açılışta MAC adresini de değiştirir; onları açık portlarından ve yanıtlarından tanır, "büyük ihtimalle" der. MAC'e güvenilemiyorsa, örneğin arada Wi-Fi genişletici varsa, yalnızca IP'ye bakar ve sonucun kesin olmadığını söyler.

### 4. Odayı elle kontrol et

![Oda kontrolü](docs/img/oda.png)

Ağda bir şey çıkmasa da **Oda kontrolü** listesini uygula. Işığı kapatıp telefonunun fenerini gezdir: mercek küçük, parlak bir nokta gibi yansır.

### 5. Kamera bulursan

1. Cihaza zarar verme. Kendisinin ve yerinin fotoğrafını çek.
2. **Raporu kaydet**.
3. İlanda veya girişte kamera olduğu yazıyor mu, bak.
4. Odada, banyoda veya başka bir özel alandaysa oradan ayrıl. Konaklama platformuna ve polise bildir. Türkiye ve AB'de acil numara 112.

### Kısayollar ve komut satırı

`F5` tarar, `Esc` durdurur, çift tık fişi çek testini açar, sağ tık cihaz menüsünü açar.

```bash
kamerabul --cli        # penceresiz tara, raporu yaz
kamerabul --cli -v     # canlı günlükle birlikte
kamerabul --version
```

## Sık sorulanlar

**Telefonumun adı neden görünmüyor?** Yeni telefonlar gizlilik için adını duyurmaz ve rastgele MAC adresi kullanır. Telefonunun Wi-Fi ayarlarındaki IP adresini listedekiyle karşılaştır.

**Hiç cihaz çıkmadı.** Ağ misafirleri birbirinden gizliyor olabilir. Güvenlik duvarı veya "yerel ağ" iznini de kontrol et.

**Evdeki kameramı bulamadı.** [Yanlış tanınan cihaz](../../issues/new/choose) bildirimi aç, çok işimize yarar.

**Telefon sürümü var mı?** Henüz yok.

## Gizlilik

Hesap, reklam ve telemetri yok. Sonuçlar bilgisayarından çıkmaz. Şifre denemez, kamera görüntüsüne bağlanmaz. Kamera veya şüpheli olmayan cihazların adları rapora yazılmaz, ama rapor IP ve MAC adreslerini içerir; herkese açık paylaşmadan önce sil.

## Deneme durumu

| Sistem | Şimdiye kadar ne denendi |
|---|---|
| Linux (Intel/AMD) | Sahte cihazlı test ağında bütün işlevler; 163 cihazlı ağ ve saldırgan cihaz |
| Windows (Intel/AMD) | Gerçek bir Windows bilgisayarda tarama ve fişi çek testi; her açılışta IP ve MAC adresini değiştiren gerçek bir Anyka kamerayla (1.0.1) |
| Linux (ARM) | Yalnızca penceresiz tarama, taklit işlemcide |
| macOS (M serisi) | Yalnızca otomatik test: pencere açılıyor, sayfalar çalışıyor. Gerçek ağ taraması denenmedi |
| Windows (Snapdragon), macOS (Intel) | Denenmedi |

Gerçek kameralarla geniş çaplı deneme henüz yapılmadı. Deneyip sonucunu bildirirsen programı herkes için iyileştirmiş olursun.

## Geliştirme

```bash
go run .               # Go 1.27 veya üstü
go test ./...
./build.sh             # bütün paketleri dist/ altına üretir
```

Mimari, puanlama kuralları ve yayın adımları: [docs/GELISTIRME.md](docs/GELISTIRME.md). Katkı: [CONTRIBUTING.md](CONTRIBUTING.md). Güvenlik bildirimi: [SECURITY.md](SECURITY.md). Sürüm notları: [CHANGELOG.md](CHANGELOG.md).

## Lisans

[MIT](LICENSE). İçerdiği açık kaynak bileşenlerin lisansları [THIRD_PARTY_LICENSES.txt](THIRD_PARTY_LICENSES.txt) dosyasındadır. Marka keşfi, [python-kasa](https://github.com/python-kasa/python-kasa), [tinytuya](https://github.com/jasonacox/tinytuya) ve [hikvision-tooling](https://github.com/cameronnewman/hikvision-tooling) gibi açık projelerin belgelediği protokollere dayanır; kodları kullanılmamıştır.

Kamera Bul, adı geçen markalarla bağlantılı değildir.
