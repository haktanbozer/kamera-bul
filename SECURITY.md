# Güvenlik / Security

Bir güvenlik açığı bulduysan herkese açık issue açma. Deponun **Security > Report a vulnerability** bölümünden özel olarak bildir.

Please don't open a public issue for a vulnerability. Report it privately through **Security > Report a vulnerability**.

## Tasarım sınırları / Design limits

- Yalnızca özel ağ aralıkları taranır (RFC 1918 ve 100.64.0.0/10). / Only private ranges are scanned.
- Şifre denenmez, görüntü istenmez, açık kullanılmaz. / No password attempts, no video requests, no exploits.
- İnternete veri gönderilmez, telemetri yoktur. / Nothing is sent to the internet; there is no telemetry.
- Ağdan gelen her veri güvenilmez sayılır: boyutu sınırlanır, temizlenir, komut olarak yorumlanmaz. / All network input is untrusted: size-limited, sanitised, never interpreted as commands.
- UPnP adresleri yalnızca yanıtı gönderen cihazın kendisine aitse açılır. / UPnP locations are followed only on the device that sent them.

Desteklenen sürüm: en son yayın. / Supported version: the latest release.
