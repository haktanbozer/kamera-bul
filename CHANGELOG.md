# Sürüm notları

Biçim [Keep a Changelog](https://keepachangelog.com/tr/1.1.0/), numaralama [Semantic Versioning](https://semver.org/lang/tr/) kurallarına uyar.

## [1.0.1] - 2026-12-25

### Düzeltildi
- Fişi çek testi cihazı artık MAC adresinden izliyor. Modem cihaza yeni bir IP verince "geri gelmedi" demiyor, eski IP'yi alan başka bir cihazı da aradığımız cihaz sanmıyor.

### Eklendi
- Her açılışta yeni MAC adresi uyduran kameralar (ör. bazı Anyka tabanlı modeller) fişi çek testinde açık portlarından ve yanıtlarından tanınıyor; sonuç "büyük ihtimalle" diye gösteriliyor.

### Değişti
- MAC adresine güvenilemediğinde (ör. Wi-Fi genişletici) test yalnızca IP'ye bakıyor ve sonucun kesin olmadığını belirtiyor.

## [1.0.0] - 2026-12-25

İlk yayın.

### Eklendi
- Windows, macOS ve Linux için kurulumsuz masaüstü uygulaması (Türkçe ve İngilizce, açık ve koyu tema).
- ARP, mDNS/HomeKit, UPnP ve ONVIF ile cihaz keşfi; kameralarda sık görülen portların kontrolü.
- TP-Link (Tapo/Kasa), Hikvision ve Dahua için markaya özel keşif, Tuya yayınlarını dinleme.
- Marka, model, ad ve bilginin kaynağı; her sonuç için "ne kadar eminiz" bilgisi.
- "Kamera değilim" diyen ama kamera portu açık olan cihazlar için çelişki uyarısı.
- Bulunan cihazın odadaki yerini bulmak için fişi çek testi.
- Çizimli oda kontrol listesi, canlı günlük, kopyalanabilir ve kaydedilebilir rapor.
- Penceresiz kullanım: `--cli`.

### Bilinen sınırlar
- Gerçek kameralarla geniş çaplı deneme henüz yapılmadı.
- IPv6 taranmaz. En yeni Tuya cihazları (3.5 protokolü) kendini belli etmeyebilir.
- Paketler ücretli bir geliştirici sertifikasıyla imzalı değildir; Windows ve macOS uyarı gösterir.
