package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

var texts = map[string]map[string]string{
	"tr": {
		"help": "Yardım",
		"scan": "Tara", "stop": "Durdur", "net": "Ağ", "find": "Yerini bul", "mine": "Bu benim", "unmine": "Benim değil",
		"copy": "Raporu kopyala", "save": "Raporu kaydet…", "copyip": "IP adresini kopyala", "copied": "Rapor kopyalandı.", "saved": "Rapor kaydedildi.", "savefail": "Rapor kaydedilemedi: %s",
		"tab_log": "Canlı günlük", "tab_room": "Oda kontrolü",
		"c_status": "Durum", "c_name": "Cihaz", "c_ip": "IP adresi", "c_mac": "MAC adresi", "c_vendor": "Üretici", "c_ports": "Açık portlar",
		"c_time": "Saat", "c_proto": "Protokol", "c_info": "Bilgi", "filter": "Süz", "clear": "Temizle",
		"ready_p": "Ağdaki cihazlara bakar, kameraya benzeyenleri nedeniyle gösterir. Genelde 2 dakikadan kısa sürer.",
		"nonet":   "Yerel bir ağ bulunamadı", "nonet_p": "Wi-Fi ağına bağlan, sonra ağ kutusunun yanındaki yenile düğmesine bas.",
		"search": "Ağdaki cihazlar aranıyor…", "identify": "Cihazların ne olduğuna bakılıyor…", "scan_p": "Genelde 2 dakikadan kısa sürer.",
		"stopped": "Tarama durduruldu", "stopped_p": "Sonuç eksik. Listede yalnızca o ana kadar incelenen cihazlar var.",
		"o_camera": "%d cihaz büyük ihtimalle kamera", "o_unsure": "%d cihazdan emin olamadık", "o_none": "Ağda kamera görünmedi", "o_blocked": "Bu ağda sağlıklı tarama yapılamadı",
		"d_camera": "Cihaz başka bir odada, girişte veya komşuda olabilir. Cihazı seçip Yerini bul'a bas.", "d_unsure": "Akıllı priz, ampul veya TV olabilir. Tanıdıklarını Bu benim diye işaretle, kalanları odada ara.",
		"d_none": "Bu, odada kamera olmadığını kanıtlamaz. Hafıza kartına kaydeden, SIM kartlı veya başka ağdaki kameralar burada görünmez.", "d_blocked": "Modem dışında cihaz görünmüyor. Ağ büyük ihtimalle misafir cihazlarını birbirinden gizliyor. Soldaki menüden Oda kontrolü'ne geç.",
		"hidden": "Bu ağ bazı cihazları senden gizliyor, liste eksik olabilir.", "partial": "Ağ çok büyük, yalnızca sana yakın adreslere bakıldı.",
		"found":    "%d cihaz",
		"l_camera": "Büyük ihtimalle kamera", "l_suspect": "Şüpheli", "l_unknown": "Anlayamadık", "l_safe": "Kamera belirtisi yok", "l_recorder": "Kamera kayıt cihazı", "l_mine": "Senin cihazın",
		"k_camera": "Kamera", "k_recorder": "Kayıt cihazı", "k_printer": "Yazıcı", "k_media": "TV veya hoparlör", "k_phone": "Telefon veya bilgisayar", "k_computer": "Bilgisayar", "k_self": "Bu bilgisayar", "k_router": "Modem", "k_other": "Bilinmeyen cihaz", "k_suspect": "Kamera olabilir",
		"e_onvif": "Kendini ağda güvenlik kamerası olarak tanıtıyor.", "e_rtsp": "Canlı görüntü yayını için kullanılan dilde yanıt verdi.", "e_rtsp_port": "Görüntü yayınında kullanılan kapı açık, ama yanıt vermedi.", "e_cam_vendor": "Güvenlik kamerası üreten bir firmanın cihazı.", "e_web_page": "Kendi web sayfası kameraya benziyor.", "e_mdns_camera": "Ağa görüntü yayını sunduğunu duyuruyor.", "e_cam_port": "Kameralarda sık görülen bir bağlantı kapısı açık.", "e_mixed_vendor": "Bu üretici kamera da yapıyor; priz, ampul veya modem de.", "e_self": "Şu an kullandığın bilgisayar.", "e_gateway": "Seni internete bağlayan cihaz.", "e_printer": "Yazıcı olarak çalışıyor.", "e_media": "Ses veya görüntü oynatıcı olarak çalışıyor.", "e_ordinary_vendor": "Telefon, bilgisayar veya ev elektroniği üreticisi.", "e_random_mac": "Telefonların gizlilik için kullandığı türde bir adresi var.", "e_no_info": "Kendini tanıtmadı ve kamera belirtisi göstermedi.",
		"recnote": "Bu kayıt cihazı girişteki yasal güvenlik kameralarına ait olabilir. Yerini işletmeye sor.",
		"tech":    "Teknik", "x_open": "açık", "x_reply": "yanıt verdi", "x_noreply": "yanıt yok", "x_maker": "MAC üreticisi", "x_web": "Web başlığı", "x_self": "Bu bilgisayarın IP adresi", "x_gw": "Varsayılan ağ geçidi", "x_rand": "MAC yerel yönetimli (rastgele)", "x_none": "Tanıtım yanıtı yok, açık port",
		"x_blocked": "İstemci izolasyonu: ARP taramasına modem dışında yanıt veren cihaz yok", "x_hidden": "Proxy ARP: çok sayıda IP aynı MAC adresiyle yanıt veriyor",
		"none": "yok", "unk": "bilinmiyor", "pick": "Nedenini görmek için listeden bir cihaz seç.",
		"do_t": "Kamera bulursan", "do": "1. Cihaza zarar verme. Yerinin ve kendisinin fotoğrafını çek.\n2. Raporu kaydet.\n3. İlanda veya girişte kamera olduğu yazıyor mu, bak.\n4. Odada, banyoda veya başka bir özel alandaysa oradan ayrıl. Konaklama platformuna ve polise bildir. Türkiye ve AB'de acil numara 112.",
		"u_title":  "Fişi çek testi",
		"u_on_new": "Büyük ihtimalle bulduk", "u_on_new_p": "Fişi takınca ağa, listedeki cihaz gibi davranan yeni bir cihaz katıldı. Yakından incele: küçük bir delik veya mercek var mı? Emin olmak için testi tekrarla.", "u_on_new_b": "Testi tekrarla",
		"u_renewed": "Cihazın MAC adresi değişmiş, bazı kameralar bunu her açılışta yapar. Açık portlarından ve yanıtlarından tanıdık.\n%s (%s) → %s (%s)", "u_rivals": "Ağa ona benzeyen birden çok cihaz katıldı, hangisi olduğunu ayıramadık: %s. Yeniden tarayıp testi tekrarla.",
		"u_moved": "Cihazın IP adresi değişti: %s → %s. MAC adresinden tanıdık.", "u_weak": "Cihazı MAC adresiyle doğrulayamadık, yalnızca IP adresine baktık. Sonuç kesin değil.",
		"u_checking": "Cihaz test edilebilir mi diye bakılıyor…", "u_checking_p": "Birkaç saniye sürer.",
		"u_ready": "Şüphelendiğin cihazın fişini çek", "u_ready_p": "Saat, adaptör, hoparlör gibi prizden çalışan bir şey olmalı. Modemin fişini çekme. Kablolu tavan cihazlarını sökme.", "u_ready_b": "Fişini çektim",
		"u_off_wait": "Ağdan kayboluyor mu, bakılıyor…", "u_off_wait_p": "En fazla bir buçuk dakika sürer. Fişi takma.",
		"u_off": "Cihaz ağdan kayboldu", "u_off_p": "Büyük ihtimalle fişini çektiğin cihaz buydu. Emin olmak için geri tak.", "u_off_b": "Geri taktım",
		"u_not_off": "Aradığımız cihaz bu değil", "u_not_off_p": "Fişi çektin ama aradığımız cihaz hâlâ ağda. Pilli de olabilir. Başka bir cihaz dene.", "u_not_off_b": "Başka cihazın fişini çektim",
		"u_on_wait": "Geri geliyor mu, bakılıyor…", "u_on_wait_p": "Cihazın açılması üç dakikayı bulabilir.",
		"u_on": "Bulduk: cihaz geri geldi", "u_on_p": "Fişini çekip taktığın cihaz, listedekiyle aynı anda gidip geldi. Yakından incele: küçük bir delik veya mercek var mı?",
		"u_not_on": "Cihaz henüz geri gelmedi", "u_not_on_p": "Açılması uzun sürüyor olabilir. Biraz bekleyip yeniden kontrol et.", "u_not_on_b": "Yeniden kontrol et",
		"u_untestable": "Bu cihaz test edilemiyor", "u_untestable_p": "Ağda görünüyor ama sorularımıza yanıt vermiyor, gidip gitmediğini anlayamayız. Odayı elle kontrol et.",
		"u_net_lost": "Ağ bağlantısı kesildi", "u_net_lost_p": "Modem de yanıt vermiyor; fişini çektiğin şey modem olabilir. Geri tak, bağlantı gelince testi baştan başlat.", "u_net_lost_b": "Testi baştan başlat",
		"room_p":         "Önce yatağı ve banyoyu gören noktalara bak. Işığı kapat, telefonunun fenerini yavaşça gezdir: mercek küçük, parlak bir nokta gibi yansır.",
		"s1":             "Duman dedektörü: Ortasında olmaması gereken bir delik var mı? Yangın için gerekli, sökme.",
		"s2":             "Havalandırma: Izgaranın arkasına fener tut.",
		"s3":             "Tablo ve çerçeve: Kenarında veya resimde küçük delik ara, arkasına bak.",
		"s4":             "Ayna: Fenerle arkasında boşluk olup olmadığını kontrol et.",
		"s5":             "Televizyon ve raf: Alt çerçeveye ve yatağa dönük süslere bak.",
		"s6":             "Çalar saat: Ekranın koyu camına yakından fener tut.",
		"s7":             "Priz ve USB adaptör: Senin olmayan adaptörleri çıkar, delik ara.",
		"s8":             "Lamba ve hoparlör: Yatağa dönük delikleri incele.",
		"s9":             "Banyo: Askı, şampuanlık, havalandırma ve ayna çevresine bak.",
		"about_p":        "Kamera Bul yalnızca tespit eder. Şifre denemez, kamera görüntüsüne bağlanmaz ve bulduklarını internete göndermez.\n\nAğda kamera görünmemesi odada kamera olmadığını kanıtlamaz: hafıza kartına kaydeden, SIM kartlı veya başka ağdaki kameralar bulunamaz.\n\nBaşkalarının telefon ve bilgisayar adları ekranda görünebilir, ama rapora yazılmaz.\n\nCanlı günlük, programın sorduğu soruları ve aldığı yanıtları gösterir; ağdaki başka trafiği yakalamaz.",
		"nav_scan":       "Tarama",
		"otherlang":      "English",
		"theme":          "Açık / koyu tema",
		"start_h":        "Kaldığın yerde kamera var mı?",
		"start_b":        "Taramayı başlat",
		"start_n":        "Yalnızca izinli olduğun ağda kullan.",
		"again":          "Yeniden tara",
		"log_p":          "Programın sorduğu sorular ve cihazların verdiği yanıtlar. Ağdaki başka trafiği göstermez.",
		"room_h":         "Odayı elle kontrol et",
		"room_n":         "%d / 9 yere bakıldı",
		"back":           "Sonuçlara dön",
		"step1":          "Fişini çek",
		"step2":          "Kaybolduğunu gör",
		"step3":          "Geri tak",
		"info_t":         "Cihaz bilgileri",
		"keys_t":         "Kısayollar",
		"keys":           "F5: taramayı başlat\nEsc: taramayı durdur\nÇift tık: cihazın yerini bul\nSağ tık: cihaz menüsü",
		"k_plug":         "Akıllı priz veya anahtar",
		"k_bulb":         "Akıllı ampul",
		"e_says_camera":  "Kendisi kamera olduğunu bildiriyor.",
		"e_model_camera": "Modeli bir kamera modeline benziyor.",
		"e_name_camera":  "Ağdaki adı kamerayı andırıyor.",
		"e_says_kind":    "Kendisi kameradan farklı bir cihaz olduğunu bildiriyor.",
		"e_says_name":    "Ağdaki adından ne olduğu anlaşılıyor.",
		"e_tuya":         "Tuya altyapılı akıllı cihaz. Türünü söylemiyor: priz de olabilir, kamera da.",
		"e_conflict":     "Çelişki: kamera olmadığını söylüyor ama kamera portu açık.",
		"b_said":         "Cihaz kendisi söyledi",
		"b_seen":         "Davranışından gördük",
		"b_guess":        "Tahmin",
		"sure":           "Ne kadar eminiz",
		"sure_high":      "Yüksek",
		"sure_medium":    "Orta",
		"sure_low":       "Düşük",
		"safenote":       "Bu, kamera olmadığının kanıtı değil. Senin değilse odada gözünle de doğrula.",
		"f_brand":        "Marka",
		"f_model":        "Model",
		"f_name":         "Ad",
		"f_place":        "Yer",
		"netchanged":     "Ağ değişmiş. Listeyi yeniledim, yeniden başlat.",
		"report":         "Kamera Bul raporu", "date": "Tarih", "result": "Sonuç", "netw": "Ağ",
	},
	"en": {
		"help": "Help",
		"scan": "Scan", "stop": "Stop", "net": "Network", "find": "Locate it", "mine": "This is mine", "unmine": "Not mine",
		"copy": "Copy report", "save": "Save report…", "copyip": "Copy IP address", "copied": "Report copied.", "saved": "Report saved.", "savefail": "Couldn't save the report: %s",
		"tab_log": "Live log", "tab_room": "Room check",
		"c_status": "Status", "c_name": "Device", "c_ip": "IP address", "c_mac": "MAC address", "c_vendor": "Maker", "c_ports": "Open ports",
		"c_time": "Time", "c_proto": "Protocol", "c_info": "Info", "filter": "Filter", "clear": "Clear",
		"ready_p": "Looks at the devices on the network and shows which resemble a camera, and why. Usually takes under 2 minutes.",
		"nonet":   "No local network found", "nonet_p": "Connect to the Wi-Fi, then press the refresh button next to the network box.",
		"search": "Looking for devices…", "identify": "Working out what each device is…", "scan_p": "Usually takes under 2 minutes.",
		"stopped": "Scan stopped", "stopped_p": "The result is incomplete. The list only has devices checked so far.",
		"o_camera": "Probably cameras: %d", "o_unsure": "Not sure about: %d", "o_none": "No camera seen on the network", "o_blocked": "This network couldn't be scanned properly",
		"d_camera": "It may be in another room, at the entrance or next door. Select the device and press Locate it.", "d_unsure": "They could be smart plugs, bulbs or a TV. Mark the ones you know as mine and look for the rest in the room.",
		"d_none": "This doesn't prove the room has no camera. Cameras that record to a memory card, use a SIM or sit on another network don't show up here.", "d_blocked": "Only the router is visible. The network is probably hiding guests' devices from each other. Open Room check in the menu on the left.",
		"hidden": "This network hides some devices from you, so the list may be incomplete.", "partial": "The network is very large, so only addresses near yours were checked.",
		"found":    "%d devices",
		"l_camera": "Probably a camera", "l_suspect": "Suspicious", "l_unknown": "Couldn't tell", "l_safe": "No sign of a camera", "l_recorder": "Camera recorder", "l_mine": "Your device",
		"k_camera": "Camera", "k_recorder": "Recorder", "k_printer": "Printer", "k_media": "TV or speaker", "k_phone": "Phone or computer", "k_computer": "Computer", "k_self": "This computer", "k_router": "Router", "k_other": "Unknown device", "k_suspect": "Possible camera",
		"e_onvif": "Announces itself on the network as a security camera.", "e_rtsp": "Answered in the protocol used for live video.", "e_rtsp_port": "A port used for video streaming is open, but it didn't answer.", "e_cam_vendor": "Made by a security camera company.", "e_web_page": "Its own web page looks like a camera's.", "e_mdns_camera": "Advertises a video stream on the network.", "e_cam_port": "A port common on cameras is open.", "e_mixed_vendor": "This maker sells cameras, but also plugs, bulbs or routers.", "e_self": "The computer you're using now.", "e_gateway": "The device that connects you to the internet.", "e_printer": "Works as a printer.", "e_media": "Works as an audio or video player.", "e_ordinary_vendor": "Made by a phone, computer or home electronics company.", "e_random_mac": "Has the kind of address phones use for privacy.", "e_no_info": "Didn't identify itself and showed no sign of being a camera.",
		"recnote": "This recorder may belong to lawful security cameras at the entrance. Ask the property where it is.",
		"tech":    "Technical", "x_open": "open", "x_reply": "answered", "x_noreply": "no answer", "x_maker": "MAC vendor", "x_web": "Web title", "x_self": "IP address of this computer", "x_gw": "Default gateway", "x_rand": "Locally administered (random) MAC", "x_none": "No discovery reply, open ports",
		"x_blocked": "Client isolation: nothing but the router answered the ARP scan", "x_hidden": "Proxy ARP: many IPs answer with the same MAC address",
		"none": "none", "unk": "unknown", "pick": "Select a device to see why it got its status.",
		"do_t": "If you find a camera", "do": "1. Don't damage it. Photograph the device and where it is.\n2. Save the report.\n3. Check whether the listing or the entrance mentions cameras.\n4. If it's in a bedroom, bathroom or other private space, leave. Report it to the booking platform and the police. The emergency number in Türkiye and the EU is 112.",
		"u_title":  "Unplug test",
		"u_on_new": "Probably found it", "u_on_new_p": "When you plugged it in, a new device that behaves like the one in the list joined the network. Look closely: is there a small hole or lens? Repeat the test to make sure.", "u_on_new_b": "Repeat the test",
		"u_renewed": "The device's MAC address has changed, which some cameras do every time they start. We recognised it by its open ports and replies.\n%s (%s) → %s (%s)", "u_rivals": "Several devices like it joined the network and we can't tell which one it is: %s. Scan again and repeat the test.",
		"u_moved": "The device's IP address changed: %s → %s. We recognised it by its MAC address.", "u_weak": "We couldn't verify the device by its MAC address and only checked its IP address, so this isn't certain.",
		"u_checking": "Checking whether this device can be tested…", "u_checking_p": "Takes a few seconds.",
		"u_ready": "Unplug the thing you suspect", "u_ready_p": "Something that runs from a socket, like a clock, adapter or speaker. Don't unplug the router. Don't take down wired ceiling devices.", "u_ready_b": "I unplugged it",
		"u_off_wait": "Watching for it to drop off the network…", "u_off_wait_p": "Takes up to a minute and a half. Keep it unplugged.",
		"u_off": "The device dropped off the network", "u_off_p": "What you unplugged was probably it. Plug it back in to make sure.", "u_off_b": "I plugged it back in",
		"u_not_off": "That's not the device", "u_not_off_p": "You unplugged something, but the device we're after is still online. It could run on a battery. Try another one.", "u_not_off_b": "I unplugged another one",
		"u_on_wait": "Watching for it to come back…", "u_on_wait_p": "It can take up to three minutes to start.",
		"u_on": "Found it: the device came back", "u_on_p": "What you unplugged went away and returned together with the device in the list. Look closely: is there a small hole or lens?",
		"u_not_on": "It hasn't come back yet", "u_not_on_p": "It may be slow to start. Wait a little and check again.", "u_not_on_b": "Check again",
		"u_untestable": "This device can't be tested", "u_untestable_p": "It's on the network but doesn't answer us, so we can't tell when it goes away. Check the room by hand.",
		"u_net_lost": "The network went down", "u_net_lost_p": "The router isn't answering either, so you may have unplugged it. Plug it back in, then restart the test once you're connected.", "u_net_lost_b": "Restart the test",
		"room_p":         "Start with spots that face the bed and bathroom. Turn off the lights and move your phone's torch slowly: a lens reflects as a small bright dot.",
		"s1":             "Smoke detector: Is there a hole that shouldn't be there? It's fire safety equipment, so leave it up.",
		"s2":             "Air vent: Shine a torch behind the grille.",
		"s3":             "Pictures and frames: Look for a small hole in the frame or picture, and look behind it.",
		"s4":             "Mirror: Use a torch to check for a hollow space behind it.",
		"s5":             "TV and shelf: Check the lower bezel and ornaments facing the bed.",
		"s6":             "Alarm clock: Shine a torch closely at the dark display.",
		"s7":             "Sockets and USB adapters: Unplug adapters that aren't yours and look for a pinhole.",
		"s8":             "Lamp and speaker: Inspect holes that face the bed.",
		"s9":             "Bathroom: Check hooks, shampoo holders, the vent and around the mirror.",
		"about_p":        "Kamera Bul only detects. It doesn't try passwords, open camera feeds or send what it finds to the internet.\n\nSeeing no camera on the network doesn't prove the room has none: cameras that record to a memory card, use a SIM or sit on another network can't be found.\n\nNames of other people's phones and computers may appear on screen but are left out of the report.\n\nThe live log shows the questions this program asks and the answers it gets; it doesn't capture other traffic.",
		"nav_scan":       "Scan",
		"otherlang":      "Türkçe",
		"theme":          "Light / dark theme",
		"start_h":        "Is there a camera where you're staying?",
		"start_b":        "Start scan",
		"start_n":        "Only use it on networks you're allowed to scan.",
		"again":          "Scan again",
		"log_p":          "The questions this program asks and the answers devices give. It doesn't show other network traffic.",
		"room_h":         "Check the room by hand",
		"room_n":         "%d of 9 spots checked",
		"back":           "Back to results",
		"step1":          "Unplug",
		"step2":          "See it vanish",
		"step3":          "Plug back in",
		"info_t":         "Device information",
		"keys_t":         "Shortcuts",
		"keys":           "F5: start scan\nEsc: stop scan\nDouble-click: locate the device\nRight-click: device menu",
		"k_plug":         "Smart plug or switch",
		"k_bulb":         "Smart bulb",
		"e_says_camera":  "Reports itself as a camera.",
		"e_model_camera": "Its model looks like a camera's.",
		"e_name_camera":  "Its network name suggests a camera.",
		"e_says_kind":    "Reports itself as something other than a camera.",
		"e_says_name":    "Its network name shows what it is.",
		"e_tuya":         "Smart device on the Tuya platform. It doesn't say what it is: could be a plug or a camera.",
		"e_conflict":     "Contradiction: says it is not a camera, but a camera port is open.",
		"b_said":         "Device said so",
		"b_seen":         "We observed it",
		"b_guess":        "Guess",
		"sure":           "How sure we are",
		"sure_high":      "High",
		"sure_medium":    "Medium",
		"sure_low":       "Low",
		"safenote":       "This doesn't prove it isn't a camera. If it's not yours, check it in the room too.",
		"f_brand":        "Brand",
		"f_model":        "Model",
		"f_name":         "Name",
		"f_place":        "Place",
		"netchanged":     "The network changed. The list is refreshed, start again.",
		"report":         "Kamera Bul report", "date": "Date", "result": "Result", "netw": "Network",
	},
}

func (a *App) t(k string, args ...any) string {
	s := texts[a.lang][k]
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}

func portList(ps []int, none string) string {
	if len(ps) == 0 {
		return none
	}
	var s []string
	for _, p := range ps {
		s = append(s, strconv.Itoa(p))
	}
	return strings.Join(s, ", ")
}

// tech, sade cümlenin altında gösterilen teknik karşılıktır.
func (a *App) tech(e Evidence, d *Device) string {
	rtsp := portList(slices.DeleteFunc(slices.Clone(d.Ports), func(p int) bool { return p != 554 && p != 8554 }), "554")
	switch e.Code {
	case "onvif":
		return "ONVIF / WS-Discovery (UDP 3702): " + e.Detail
	case "rtsp":
		s := "RTSP OPTIONS " + a.t("x_reply") + ", TCP " + rtsp
		if e.Detail != "" {
			s += ", Server: " + e.Detail
		}
		return s
	case "rtsp_port":
		return "TCP " + rtsp + " " + a.t("x_open") + ", RTSP: " + a.t("x_noreply")
	case "cam_vendor", "mixed_vendor", "ordinary_vendor":
		return fmt.Sprintf("%s (OUI %.8s): %s", a.t("x_maker"), d.MAC, d.Vendor)
	case "web_page":
		return a.t("x_web") + ": " + e.Detail
	case "mdns_camera":
		return "mDNS: " + e.Detail
	case "cam_port":
		return "TCP " + e.Detail + " " + a.t("x_open")
	case "says_camera", "says_kind", "model_camera", "name_camera", "says_name":
		return e.Detail
	case "tuya":
		return "Tuya (UDP 6666/6667)"
	case "conflict":
		return "TCP " + portList(slices.DeleteFunc(slices.Clone(d.Ports), func(p int) bool { return !slices.Contains([]int{554, 8554, 34567, 37777}, p) }), rtsp)
	case "self":
		return a.t("x_self") + ": " + d.IP
	case "gateway":
		return a.t("x_gw") + ": " + d.IP
	case "printer":
		if slices.Contains(d.Ports, 9100) {
			return "TCP 9100 " + a.t("x_open")
		}
		return "mDNS: IPP"
	case "media":
		return "mDNS / SSDP: Cast, AirPlay, DLNA"
	case "random_mac":
		return a.t("x_rand") + ": " + d.MAC
	}
	return a.t("x_none") + ": " + portList(d.Ports, a.t("none"))
}
