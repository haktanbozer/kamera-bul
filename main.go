// Kamera Bul: bulunduğun ağdaki kameraları arar. Yalnızca tespit eder;
// şifre denemez, görüntüye bağlanmaz, hiçbir veriyi dışarı göndermez.
package main

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	tk "modernc.org/tk9.0"
	"modernc.org/tk9.0/extensions/eval"
)

//go:embed VERSION
var versionFile string

// version tek yerde, VERSION dosyasında durur.
var version = strings.TrimSpace(versionFile)

//go:embed gui.tcl
var guiTcl string

//go:embed data/room.svg
var roomSVG string

//go:embed winres/icon.png
var iconPNG []byte

type App struct {
	s       *Scanner
	lang    string
	nets    []Network
	mine    map[string]bool
	sel     string
	version int
	logged  int
	st      ScanState
	unplug  UnplugState
	upOpen  bool
	dark    bool
}

// call, Tcl yordamını çağırır. Sözcükler ayrı ayrı gittiği için cihazların
// ağdan gelen adları asla komut olarak yorumlanmaz.
func call(words ...string) string {
	r, err := eval.Evalv(words...)
	if err != nil {
		fmt.Fprintln(os.Stderr, words[0], err)
	}
	return r
}

func b(v bool) string {
	if v {
		return "1"
	}
	return "0"
}

// cli, pencere açmadan tarar ve raporu yazar (ekransız bilgisayarlar ve testler için).
func cli() error {
	nets, err := listNetworks()
	if err != nil {
		return err
	}
	i := slices.IndexFunc(nets, func(n Network) bool { return n.Default })
	if i < 0 {
		if len(nets) == 0 {
			return errors.New(texts[systemLang()]["nonet"])
		}
		i = 0
	}
	a := &App{s: &Scanner{}, lang: systemLang(), mine: map[string]bool{}}
	a.s.Start(nets[i])
	for a.st.Phase != "done" {
		time.Sleep(200 * time.Millisecond)
		a.st, _, _, _ = a.s.Snapshot(0)
	}
	if slices.Contains(os.Args, "-v") {
		_, _, evs, _ := a.s.Snapshot(0)
		for _, e := range evs {
			fmt.Printf("%s %-15s %-8s %s\n", e.Time.Format("15:04:05.000"), e.IP, e.Proto, e.Info)
		}
	}
	fmt.Print(a.report())
	return nil
}

func main() {
	selftest := false
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--cli":
			if err := cli(); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		case "--version":
			fmt.Println("Kamera Bul", version)
			return
		case "--selftest": // pencereyi açar, sayfaları dolaşır ve kapanır (CI için)
			selftest = true
		}
	}
	tk.InitializeExtension("eval")
	a := &App{s: &Scanner{}, lang: systemLang(), mine: map[string]bool{}, version: -1, dark: systemDark()}
	if _, err := eval.Eval(guiTcl); err != nil {
		panic(err)
	}
	if _, err := eval.Evalv("build", roomSVG, a.theme()); err != nil {
		panic(err)
	}
	tk.App.IconPhoto(tk.DefaultIcon(), tk.NewPhoto(tk.Data(iconPNG)))
	titleBar(call("hwnd"), a.dark)
	a.relabel()
	a.loadNets()
	tk.Bind(tk.App, "<<Act>>", tk.Command(a.act))
	tk.NewTicker(250*time.Millisecond, a.refresh)
	if selftest {
		a.selftest()
	}
	tk.App.Wait()
}

func (a *App) selftest() {
	steps := []func(){
		func() { call("goto", "log") }, func() { call("goto", "room") }, func() { call("goto", "help") },
		func() { a.dark = !a.dark; call("set_theme", a.theme()); call("goto", "scan") },
		func() { fmt.Println("selftest ok", version); tk.Destroy(tk.App) },
	}
	n := 0
	tk.NewTicker(300*time.Millisecond, func() {
		if n < len(steps) {
			steps[n]()
			n++
		}
	})
}

func (a *App) theme() string {
	if a.dark {
		return "dark"
	}
	return "light"
}

func (a *App) relabel() {
	words := []string{"labels", "version", "Kamera Bul " + version}
	for k, v := range texts[a.lang] {
		words = append(words, k, v)
	}
	call(words...)
}

func (a *App) loadNets() {
	a.nets, _ = listNetworks()
	words, cur := []string{"nets", "0"}, 0
	for i, n := range a.nets {
		if n.Default {
			cur = i
		}
		words = append(words, fmt.Sprintf("%s (%s)", n.Iface, n.Range))
	}
	words[1] = fmt.Sprint(cur)
	call(words...)
	a.draw()
}

// level, kullanıcının "Bu benim" işaretini hesaba katar.
func (a *App) level(d *Device) Level {
	if a.mine[d.id()] && d.Level != LevelCamera {
		return LevelSafe
	}
	return d.Level
}

func (a *App) count(ls ...Level) (n int) {
	for _, d := range a.st.Devices {
		for _, l := range ls {
			if a.level(d) == l {
				n++
			}
		}
	}
	return
}

func (a *App) outcome() Outcome {
	switch {
	case a.st.Outcome == OutcomeBlocked:
		return OutcomeBlocked
	case a.count(LevelCamera) > 0:
		return OutcomeCamera
	case a.count(LevelSuspect, LevelUnknown) > 0:
		return OutcomeUnsure
	}
	return OutcomeNone
}

func (a *App) headline() string {
	switch o := a.outcome(); o {
	case OutcomeCamera:
		return a.t("o_camera", a.count(LevelCamera))
	case OutcomeUnsure:
		return a.t("o_unsure", a.count(LevelSuspect, LevelUnknown))
	default:
		return a.t("o_" + string(o))
	}
}

func (a *App) name(d *Device) string {
	if d.Role == "self" {
		if d.Name == "" {
			return a.t("k_self")
		}
		return d.Name + " (" + a.t("k_self") + ")"
	}
	personal := d.Kind == "phone" || d.Kind == "computer"
	switch {
	case personal && d.Name != "":
		return d.Name
	case d.Model != "":
		if d.Brand == "" || strings.Contains(strings.ToLower(d.Model), strings.ToLower(d.Brand)) {
			return d.Model
		}
		return d.Brand + " " + d.Model
	case d.Name != "":
		return d.Name
	case d.Brand != "" && d.Kind != "camera" && d.Kind != "recorder":
		return d.Brand
	case (d.Kind == "other" || d.Kind == "suspect") && d.Vendor != "":
		return d.Vendor
	}
	return a.t("k_" + d.Kind)
}

func (a *App) label(d *Device) string {
	switch {
	case a.mine[d.id()] && d.Level != LevelCamera:
		return a.t("l_mine")
	case d.Kind == "recorder":
		return a.t("l_recorder")
	}
	return a.t("l_" + string(d.Level))
}

func (a *App) current() *Device {
	for _, d := range a.st.Devices {
		if d.id() == a.sel {
			return d
		}
	}
	return nil
}

// refresh saniyede dört kez çalışır, yalnızca değişen kısmı çizer.
func (a *App) refresh() {
	st, up, evs, v := a.s.Snapshot(a.logged)
	for _, e := range evs {
		call("log_add", e.Time.Format("15:04:05.000"), e.IP, e.Proto, e.Info)
	}
	a.logged += len(evs)
	if v == a.version {
		return
	}
	a.version, a.st, a.unplug = v, st, up
	if a.sel == "" && st.Phase == "done" && len(st.Devices) > 0 {
		a.sel = st.Devices[0].id() // en şüpheli olanı baştan göster
	}
	a.draw()
}

func (a *App) draw() {
	st := a.st
	call("dev_clear")
	for _, d := range st.Devices {
		call("dev_row", d.id(), d.IP, string(a.level(d)), d.Kind, a.name(d), a.label(d))
	}
	call("dev_done", a.sel)

	view := "res"
	switch {
	case st.Running:
		p := a.t("scan_p")
		if len(st.Devices) > 0 {
			p = a.t("found", len(st.Devices))
		}
		call("banner", "info", a.t(st.Phase), p, fmt.Sprint(st.Progress))
	case st.Phase == "stopped":
		call("banner", "none", a.t("stopped"), a.t("stopped_p"), "")
	case st.Phase == "done":
		o := a.outcome()
		p := a.t("d_" + string(o))
		if o == OutcomeBlocked {
			p += "\n" + a.t("tech") + ": " + a.t("x_blocked")
		} else if st.Hidden {
			p += "\n" + a.t("hidden") + " " + a.t("tech") + ": " + a.t("x_hidden")
		}
		if st.Network.Partial {
			p += "\n" + a.t("partial")
		}
		kind := map[Outcome]string{OutcomeCamera: "camera", OutcomeUnsure: "unsure", OutcomeNone: "none", OutcomeBlocked: "unsure"}[o]
		call("banner", kind, a.headline(), p, "")
	case len(a.nets) == 0:
		call("banner", "unsure", a.t("nonet"), a.t("nonet_p"), "")
	default:
		view = "start"
	}
	call("view", view)
	a.drawDetail()
	a.drawUnplug()
}

func (a *App) drawDetail() {
	d := a.current()
	finished := a.st.Phase == "done" || a.st.Phase == "stopped"
	testable := d != nil && finished && d.Role == ""
	canMine := testable && d.Level != LevelCamera && d.Level != LevelSafe
	mineLabel := a.t("mine")
	if d != nil && a.mine[d.id()] {
		mineLabel = a.t("unmine")
	}
	goLabel := a.t("start_b")
	switch {
	case a.st.Running:
		goLabel = a.t("stop")
	case finished:
		goLabel = a.t("again")
	}
	call("buttons", b(!a.st.Running && len(a.nets) > 0), b(a.st.Running), b(testable), b(canMine), b(finished), mineLabel, goLabel)
	if d == nil {
		call("detail", "p", a.t("pick"))
		return
	}
	w := []string{"detail", "h", a.name(d), string(a.level(d)), a.label(d),
		"p", a.t("sure") + ": " + a.t("sure_"+d.Sure)}
	for _, e := range d.Evidence {
		w = append(w, "p", "• "+a.t("e_"+e.Code), "tech", a.t("b_"+basisOf(e))+" — "+a.tech(e, d))
	}
	if d.Level == LevelSafe && d.Role == "" {
		w = append(w, "p", a.t("safenote"))
	}
	if d.Kind == "recorder" {
		w = append(w, "p", a.t("recnote"))
	}
	w = append(w, "b", a.t("info_t"))
	for _, c := range d.Info {
		w = append(w, "k", a.t("f_"+c.Field)+"\t"+c.Value+" ("+c.Source+")")
	}
	for _, x := range [][2]string{{"c_ip", d.IP}, {"c_mac", d.MAC}, {"c_vendor", d.Vendor}} {
		if x[1] != "" {
			w = append(w, "k", a.t(x[0])+"\t"+x[1])
		}
	}
	w = append(w, "k", a.t("c_ports")+"\t"+portList(d.Ports, a.t("none")))
	if d.Level == LevelCamera {
		w = append(w, "b", a.t("do_t"), "p", a.t("do"))
	}
	call(w...)
}

func (a *App) drawUnplug() {
	if !a.upOpen || a.unplug.Phase == "" {
		return
	}
	ph := "u_" + a.unplug.Phase
	next := map[string]string{"ready": "off", "not_off": "off", "off": "on", "not_on": "on", "net_lost": "begin", "on_new": "begin"}[a.unplug.Phase]
	busy := a.unplug.Phase == "checking" || strings.HasSuffix(a.unplug.Phase, "_wait")
	step := map[string]string{"off_wait": "1", "not_off": "0", "off": "2", "on_wait": "2", "not_on": "2", "on": "3", "on_new": "3"}[a.unplug.Phase]
	if step == "" {
		step = "0"
	}
	title, text := a.t("u_title"), a.t(ph+"_p")
	if d := a.current(); d != nil {
		title += ": " + a.name(d) + " (" + d.IP + ")"
		if a.unplug.FromMAC != "" {
			text += "\n" + a.t("u_renewed", a.unplug.From, a.unplug.FromMAC, d.IP, d.MAC)
		} else if a.unplug.From != "" {
			text += "\n" + a.t("u_moved", a.unplug.From, d.IP)
		}
	}
	if a.unplug.Rivals != "" {
		text += "\n" + a.t("u_rivals", a.unplug.Rivals)
	}
	if a.unplug.Weak && !busy && a.unplug.Phase != "untestable" && a.unplug.Phase != "net_lost" {
		text += "\n" + a.t("u_weak")
	}
	call("unplug", title, a.t(ph), text, texts[a.lang][ph+"_b"], next, b(busy), step)
}

func (a *App) report() string {
	var s strings.Builder
	p := func(f string, v ...any) { fmt.Fprintf(&s, f+"\n", v...) }
	p("%s", a.t("report"))
	p("Kamera Bul %s", version)
	p("%s: %s", a.t("date"), a.st.Finished.Format("02.01.2006 15:04 -07:00"))
	p("%s: %s", a.t("netw"), a.st.Network.Range)
	if a.st.Phase == "stopped" {
		p("%s: %s. %s", a.t("result"), a.t("stopped"), a.t("stopped_p"))
	} else {
		p("%s: %s", a.t("result"), a.headline())
		p("%s", a.t("d_"+string(a.outcome())))
	}
	if a.st.Hidden {
		p("%s", a.t("hidden"))
	}
	if a.st.Network.Partial {
		p("%s", a.t("partial"))
	}
	or := func(v string) string {
		if v == "" {
			return a.t("unk")
		}
		return v
	}
	for _, orig := range a.st.Devices {
		d := orig
		if lv := d.Level; lv != LevelCamera && lv != LevelSuspect {
			// Başkalarının telefon ve bilgisayar adları rapora girmez.
			c := *orig
			c.Name = ""
			d = &c
		}
		p("\n- %s: %s", a.label(d), a.name(d))
		p("  IP: %s | MAC: %s | %s: %s | %s: %s", d.IP, or(d.MAC), a.t("c_vendor"), or(d.Vendor), a.t("c_ports"), portList(d.Ports, a.t("none")))
		p("  %s: %s", a.t("sure"), a.t("sure_"+d.Sure))
		for _, c := range d.Info {
			if c.Field != "name" || d.Name != "" {
				p("  %s: %s (%s)", a.t("f_"+c.Field), c.Value, c.Source)
			}
		}
		for _, e := range d.Evidence {
			if e.Code == "says_name" && d.Name == "" {
				e.Detail = "…"
			}
			p("  %s [%s — %s]", a.t("e_"+e.Code), a.t("b_"+basisOf(e)), a.tech(e, d))
		}
	}
	return s.String()
}

func (a *App) act() {
	f := strings.Fields(call("pop"))
	if len(f) == 0 {
		return
	}
	finished := a.st.Phase == "done" || a.st.Phase == "stopped"
	d := a.current()
	switch f[0] {
	case "toggle":
		if a.st.Running {
			a.s.Stop()
			return
		}
		a.startScan()
	case "scan":
		a.startScan()
	case "stop":
		a.s.Stop()
	case "nets":
		if !a.st.Running {
			a.loadNets()
		}
	case "select":
		if id := call("selected"); id != a.sel && id != "" {
			a.sel = id
			a.drawDetail()
		}
	case "ctx":
		a.sel = call("selected")
		a.drawDetail()
		call("popup", f[1], f[2])
	case "find":
		if d != nil && finished && d.Role == "" && a.s.UnplugStep("begin", d.id()) {
			a.upOpen = true
			call("goto", "unplug")
			a.refresh()
		}
	case "up":
		a.s.UnplugStep(f[1], a.unplug.ID)
		a.refresh()
	case "upclose":
		a.s.StopUnplug()
		a.closeUnplug()
	case "mine":
		if d != nil && finished && d.Role == "" && d.Level != LevelCamera && d.Level != LevelSafe {
			a.mine[d.id()] = !a.mine[d.id()]
			a.draw()
		}
	case "copyip":
		if d != nil {
			call("clip", d.IP)
		}
	case "copy":
		if finished {
			call("clip", a.report())
			call("toast", a.t("copied"))
		}
	case "save":
		if !finished {
			return
		}
		if path := call("savefile"); path != "" {
			note := a.t("saved")
			if err := os.WriteFile(path, []byte("\ufeff"+a.report()), 0o600); err != nil {
				note = a.t("savefail", err)
			}
			call("toast", note)
		}
	case "lang":
		a.lang = map[string]string{"tr": "en", "en": "tr"}[a.lang]
		a.relabel()
		a.draw()
	case "theme":
		a.dark = !a.dark
		call("set_theme", a.theme())
		titleBar(call("hwnd"), a.dark)
	case "exit":
		a.s.Stop()
		tk.Destroy(tk.App)
	}
}

func (a *App) closeUnplug() {
	a.upOpen = false
	call("unplug_close")
}

func (a *App) startScan() {
	var i int
	fmt.Sscan(call("netidx"), &i)
	if a.st.Running || i < 0 || i >= len(a.nets) {
		return
	}
	now, _ := listNetworks()
	n, ok := refind(a.nets[i], now)
	if !ok {
		a.loadNets()
		call("toast", a.t("netchanged"))
		return
	}
	if !a.s.Start(n) {
		return
	}
	a.sel, a.logged, a.mine = "", 0, map[string]bool{}
	a.closeUnplug()
	call("log_clear")
	call("goto", "scan")
	a.refresh()
}
