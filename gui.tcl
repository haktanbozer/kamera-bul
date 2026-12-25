# Pencerenin görünümü. Program mantığı Go tarafındadır: düğmeler "act" ile olay
# gönderir, Go da buradaki yordamları çağırarak ekranı doldurur.
set acts {}
proc act {args} { lappend ::acts $args; event generate . <<Act>> -when tail }
proc pop {} { set a [lindex $::acts 0]; set ::acts [lrange $::acts 1 end]; return $a }
proc px {n} { expr {round($n * $::S)} }

# ---------- Renkler ----------
set pal(light) {
    bg #f5f6f6 card #ffffff line #dde2e4 ink #14262d soft #56676e hover #eceff0 sel #dcf0f6 press #dfe4e6
    prim #0f6f8c primh #0c5e77 primink #ffffff side #10303a sideh #1b4350 sidesel #28596a sideink #e6f3f7
    infobg #dff2f8 infoink #0d3441 camerabg #c9241a cameraink #ffffff unsurebg #ffe2b3 unsureink #3d2500 nonebg #e6eaeb noneink #14262d
    red #c9241a orange #9a4d00 thumb #b9c3c7 thumbh #8d9a9f off #9aa7ac
}
set pal(dark) {
    bg #0f171a card #192428 line #2e3d43 ink #e9f1f3 soft #a3b4ba hover #223037 sel #1d4250 press #2b3b42
    prim #4fb9d6 primh #74cbe2 primink #06222b side #091013 sideh #17262c sidesel #21414c sideink #dcebf0
    infobg #163642 infoink #dff3f9 camerabg #b3261c cameraink #ffffff unsurebg #4a3310 unsureink #ffe4b8 nonebg #243136 noneink #e9f1f3
    red #ff8478 orange #ffb966 thumb #45565d thumbh #6b7d84 off #64757c
}
proc C {k} { dict get $::P $k }

# ---------- Çizimler ----------
proc svg {name w h body} {
    image create photo $name -format [list svg -scale $::S] \
        -data "<svg xmlns='http://www.w3.org/2000/svg' width='$w' height='$h' viewBox='0 0 $w $h'>$body</svg>"
}
# Resimler büyük ve kartlarda saydamsızdır: küçük resim yüzlerce kez döşenir,
# bu da Windows'ta pencereyi gözle görülür biçimde yavaşlatır.
proc rr {name w h r fill {stroke none} {bg {}}} {
    set back [expr {$bg eq "" ? "" : "<rect width='$w' height='$h' fill='$bg'/>"}]
    svg $name $w $h "$back<rect x='0.75' y='0.75' width='[expr {$w-1.5}]' height='[expr {$h-1.5}]' rx='$r' fill='$fill' stroke='$stroke' stroke-width='1.5'/>"
}
# 24x24 çizgi simgeler
array set glyph {
    camera   {<path d='M4 8h11v8H4zM15 11l5-3v8l-5-3'/>}
    recorder {<path d='M3 8h18v9H3zM6 12.5h5M16 12.5h2'/>}
    printer  {<path d='M7 9V4h10v5M7 17H4V9h16v8h-3M7 14h10v6H7z'/>}
    media    {<path d='M3 5h18v11H3zM9 20h6M12 16v4'/>}
    phone    {<path d='M7 3h10v18H7zM11 18h2'/>}
    computer {<path d='M5 5h14v10H5zM2 19h20'/>}
    router   {<path d='M3 14h18v6H3zM7 17h1M11 17h1M8 14V7M16 14V7'/>}
    other    {<path d='M9 9.5a3 3 0 1 1 4 2.8c-.8.4-1 .9-1 1.7M12 17.5v.3'/>}
    suspect  {<path d='M12 6v7M12 17v.3'/>}
    scan     {<circle cx='11' cy='11' r='6.5'/><path d='M16 16l5 5'/>}
    log      {<path d='M4 6h16M4 12h16M4 18h10'/>}
    room     {<path d='M3 19v-7h18v7M3 16h18M5 12V7h14v5'/>}
    help     {<circle cx='12' cy='12' r='9'/><path d='M12 11v5M12 7.6v.3'/>}
    refresh  {<path d='M19 12a7 7 0 1 1-2-5M19 4v4h-4'/>}
    theme    {<path d='M19 14.5A8 8 0 1 1 10 4.5a6.5 6.5 0 0 0 9 10z'/>}
    lang     {<circle cx='12' cy='12' r='9'/><path d='M3 12h18M12 3c-5 5-5 13 0 18M12 3c5 5 5 13 0 18'/>}
    back     {<path d='M14 5l-7 7 7 7'/>}
    plug     {<path d='M9 3v5M15 3v5M6 8h12v3a6 6 0 0 1-12 0zM12 17v4'/>}
    bulb     {<path d='M9 17h6M10 20.5h4M9 17c0-3-3-4-3-8a6 6 0 0 1 12 0c0 4-3 5-3 8'/>}
    check    {<path d='M5 12.5l4.5 4.5L19 7.5'/>}
}
set glyph(self) $glyph(computer)
proc icon {name g color {size 20}} {
    svg $name $size $size "<g transform='scale([expr {$size/24.0}])' fill='none' stroke='$color' stroke-width='1.9' stroke-linecap='round' stroke-linejoin='round'>$::glyph($g)</g>"
}
proc badge {name g bg fg} {
    svg $name 34 34 "<circle cx='17' cy='17' r='16' fill='$bg'/><g transform='translate(6.5 6.5) scale(0.875)' fill='none' stroke='$fg' stroke-width='1.9' stroke-linecap='round' stroke-linejoin='round'>$::glyph($g)</g>"
}

# Aynı adlı resimler yeniden çizilir; bütün pencere kendiliğinden yenilenir.
proc draw_images {} {
    set none "fill='none'"
    foreach {n f s} [list card [C card] [C line] info [C infobg] none camera [C camerabg] none unsure [C unsurebg] none none [C nonebg] none] { rr c.$n 640 [expr {$n eq "card" ? 480 : 110}] 12 $f $s [C bg] }
    rr b.p 200 36 9 [C prim]; rr b.ph 200 36 9 [C primh]; rr b.pf 200 36 9 [C primh] [C ink]
    rr b.s 200 36 9 [C card] [C line]; rr b.sh 200 36 9 [C hover] [C line]; rr b.sp 200 36 9 [C press] [C line]; rr b.sf 200 36 9 [C card] [C prim]
    rr b.off 200 36 9 [C hover]
    rr n.n 200 36 9 [C side] none [C side]; rr n.h 200 36 9 [C sideh] none [C side]; rr n.s 200 36 9 [C sidesel] none [C side]
    rr s.t 8 24 3.2 [C thumb]; rr s.h 8 24 3.2 [C thumbh]; svg s.0 8 24 "<rect width='8' height='24' fill='[C card]'/>"
    svg k.0 22 22 "<rect x='1.5' y='1.5' width='19' height='19' rx='5' fill='[C card]' stroke='[C soft]' stroke-width='1.5'/>"
    svg k.1 22 22 "<rect x='1' y='1' width='20' height='20' rx='5' fill='[C prim]'/><path d='M6 11.5l3.5 3.5L16 8' fill='none' stroke='[C primink]' stroke-width='2.2' stroke-linecap='round' stroke-linejoin='round'/>"
    svg k.f 22 22 "<rect x='1.5' y='1.5' width='19' height='19' rx='5' fill='[C card]' stroke='[C prim]' stroke-width='2.5'/>"
    svg arrow 30 18 "<path d='M9 7l4 4 4-4' fill='none' stroke='[C soft]' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'/>"
    foreach g {scan log room help theme lang} { icon i.$g $g [C sideink] }
    icon i.refresh refresh [C ink]; icon i.back back [C ink]
    foreach {k g} {info scan camera camera unsure suspect none scan} { icon r.$k $g [C ${k}ink] 34 }
    foreach k {camera recorder printer media phone computer router plug bulb other suspect} {
        badge d.camera.$k $k [C camerabg] #ffffff
        badge d.suspect.$k $k [C unsurebg] [C unsureink]
        badge d.unknown.$k $k [C infobg] [C infoink]
        badge d.safe.$k $k [C nonebg] [C soft]
    }
    foreach i {1 2 3} {
        svg st.$i.0 30 30 "<circle cx='15' cy='15' r='13' fill='none' stroke='[C off]' stroke-width='2'/>"
        svg st.$i.1 30 30 "<circle cx='15' cy='15' r='14' fill='[C prim]'/>"
    }
    svg logo 34 34 "<rect width='34' height='34' rx='9' fill='#8fd6ea'/><path d='M8 11h18q2 0 2 2v8q0 2-2 2H8q-2 0-2-2v-8q0-2 2-2z' fill='#0e2a33'/><circle cx='17' cy='17' r='5' fill='#fff'/><circle cx='17' cy='17' r='3' fill='#0e2a33'/><circle cx='25' cy='13.6' r='1.2' fill='#ff5a4c'/>"
}

proc make_theme {} {
    ttk::style theme create modern -parent clam
    ttk::style theme use modern
    set b [px 12]; set p [px 8]
    # Kartlar
    foreach n {card info camera unsure none} {
        ttk::style element create $n.bg image c.$n -border [px 14] -width [px 40] -height [px 40] -sticky nswe
        ttk::style layout $n.TFrame [list $n.bg -sticky nswe]
    }
    # Düğmeler
    ttk::style element create P.bg image [list b.p disabled b.off pressed b.ph active b.ph focus b.pf] -border $b -padding 0 -width [px 36] -height [px 36] -sticky nswe
    ttk::style element create S.bg image [list b.s disabled b.s pressed b.sp active b.sh focus b.sf] -border $b -padding 0 -width [px 36] -height [px 36] -sticky nswe
    foreach n {P S} { ttk::style layout $n.TButton [list $n.bg -sticky nswe -children {Button.padding -sticky nswe -children {Button.label -sticky nswe}}] }
    ttk::style element create N.bg image [list n.n selected n.s active n.h focus n.h] -border $b -padding 0 -width [px 36] -height [px 36] -sticky nswe
    foreach n {N.TRadiobutton N.TButton} { ttk::style layout $n {N.bg -sticky nswe -children {Button.padding -sticky nswe -children {Button.label -sticky nswe}}} }
    # Alanlar
    ttk::style element create F.bg image [list b.s focus b.sf active b.sh] -border $b -padding 0 -width [px 36] -height [px 36] -sticky nswe
    ttk::style element create F.arrow image arrow -sticky {} -padding [list 0 0 $p 0]
    ttk::style layout TCombobox {F.bg -sticky nswe -children {F.arrow -side right -sticky ns Combobox.padding -expand 1 -sticky nswe -children {Combobox.textarea -sticky nswe}}}
    ttk::style layout TEntry {F.bg -sticky nswe -children {Entry.padding -sticky nswe -children {Entry.textarea -sticky nswe}}}
    # Kutucuk ve kaydırma çubuğu
    ttk::style element create K.ind image [list k.0 selected k.1 focus k.f] -sticky n
    ttk::style layout TCheckbutton {K.ind -side left -sticky n}
    ttk::style element create V.thumb image [list s.t disabled s.0 active s.h] -border [px 4] -sticky ns
    ttk::style layout Vertical.TScrollbar {V.thumb -expand 1 -sticky nswe}
    ttk::style layout Treeview {Treeview.treearea -sticky nswe}
    ttk::style layout Heading {Treeheading.cell -sticky nswe Treeheading.padding -sticky nswe -children {Treeheading.text -sticky we}}
    ttk::style layout Item {Treeitem.padding -sticky nswe -children {Treeitem.image -side left -sticky {} Treeitem.text -side left -sticky {}}}
}

proc colors {} {
    . configure -background [C bg]
    ttk::style configure . -background [C bg] -foreground [C ink] -font TkDefaultFont -borderwidth 0 -focuscolor [C prim]
    ttk::style configure Side.TFrame -background [C side]
    ttk::style configure Side.TLabel -background [C side] -foreground [C sideink]
    ttk::style configure In.TFrame -background [C card]
    ttk::style configure Card.TLabel -background [C card]
    ttk::style configure Soft.TLabel -foreground [C soft]
    ttk::style configure SoftCard.TLabel -foreground [C soft] -background [C card]
    ttk::style configure Title.TLabel -font H1
    ttk::style configure TitleCard.TLabel -font H1 -background [C card]
    ttk::style configure Toast.TLabel -background [C ink] -foreground [C bg] -padding [list [px 16] [px 10]]
    foreach k {info camera unsure none} {
        ttk::style configure $k.TLabel -background [C ${k}bg] -foreground [C ${k}ink]
        ttk::style configure $k.H.TLabel -background [C ${k}bg] -foreground [C ${k}ink] -font H1
        ttk::style configure $k.Horizontal.TProgressbar -troughcolor [C card] -background [C prim] -bordercolor [C card] -lightcolor [C prim] -darkcolor [C prim] -thickness [px 8]
    }
    ttk::style configure P.TButton -background [C card] -foreground [C primink] -font B -padding [list [px 18] [px 9]] -anchor center
    ttk::style map P.TButton -foreground [list disabled [C off]]
    ttk::style configure Big.P.TButton -font H2 -padding [list [px 30] [px 13]]
    ttk::style configure S.TButton -background [C card] -foreground [C ink] -padding [list [px 14] [px 9]] -anchor center
    ttk::style map S.TButton -foreground [list disabled [C off]]
    ttk::style configure Pg.P.TButton -background [C bg]; ttk::style configure Pg.S.TButton -background [C bg]
    ttk::style configure Ic.Pg.S.TButton -padding [px 8]
    foreach n {P.TButton S.TButton} { ttk::style map $n -background {} }
    foreach n {N.TRadiobutton N.TButton} { ttk::style configure $n -background [C side] -foreground [C sideink] -padding [list [px 12] [px 10]] -anchor w; ttk::style map $n -background {} -foreground [list] }
    ttk::style configure TCheckbutton -background [C card]; ttk::style map TCheckbutton -background {}
    ttk::style configure TCombobox -foreground [C ink] -padding [list [px 12] [px 8]] -selectbackground [C card] -selectforeground [C ink] -insertcolor [C ink]
    ttk::style map TCombobox -foreground [list disabled [C off]] -selectbackground {} -selectforeground {} -fieldbackground {}
    ttk::style configure TEntry -foreground [C ink] -padding [list [px 12] [px 8]] -insertcolor [C ink] -selectbackground [C prim] -selectforeground [C primink]
    ttk::style configure Vertical.TScrollbar -background [C card]
    ttk::style configure Treeview -background [C card] -fieldbackground [C card] -foreground [C ink] -rowheight [px 48] -indent 0
    ttk::style configure Log.Treeview -rowheight [px 28]
    ttk::style map Treeview -background [list selected [C sel]] -foreground [list selected [C ink]]
    ttk::style configure Heading -background [C card] -foreground [C soft] -padding [list [px 8] [px 8]]
    ttk::style map Heading -background [list active [C hover]]
    ttk::style configure Item -padding [list [px 8] 0 0 0]
    foreach {o v} [list background [C card] foreground [C ink] selectBackground [C sel] selectForeground [C ink] borderWidth 0 font TkDefaultFont] {
        option add *TCombobox*Listbox.$o $v
        catch { [ttk::combobox::PopdownWindow $::net].f.l configure -[string tolower $o] $v }
    }
    foreach t [list $::tx $::ht] { $t configure -background [C card] -foreground [C ink] -selectbackground [C sel] -selectforeground [C ink] }
    foreach t [list $::tx $::ht] {
        $t tag configure tech -foreground [C soft]; $t tag configure k -foreground [C soft]
        $t tag configure camera -foreground [C red]; $t tag configure suspect -foreground [C orange]
        $t tag configure unknown -foreground [C soft]; $t tag configure safe -foreground [C soft]
    }
    foreach {l c} {camera red suspect orange unknown soft safe soft} { $::tv tag configure s.$l -foreground [C $c] }
    $::tv tag configure s.camera -font B; $::tv tag configure s.suspect -font B
    foreach p {ONVIF RTSP SADP DHIP} { $::lg tag configure $p -foreground [C red] }
    .ctx configure -background [C card] -foreground [C ink] -activebackground [C sel] -activeforeground [C ink] -borderwidth 1 -relief flat
    $::rc configure -background [C card]
}

proc set_theme {name} { set ::P $::pal($name); draw_images; colors }

# ---------- Yerleşim ----------
proc build {roomsvg theme} {
    set ::S [expr {max(1.0, [tk scaling] / 1.3333)}]
    wm title . "Kamera Bul"
    wm withdraw .
    . configure -padx 0 -pady 0
    set w [expr {min([px 1180], [winfo screenwidth .] - 40)}]
    set h [expr {min([px 760], [winfo screenheight .] - 90)}]
    wm geometry . ${w}x$h+[expr {([winfo screenwidth .]-$w)/2}]+[expr {([winfo screenheight .]-$h)/3}]
    wm minsize . [px 940] [px 600]
    foreach {f sz wt} {B 0 bold H2 12 bold H1 17 bold} {
        font create $f {*}[font actual TkDefaultFont]
        font configure $f -weight $wt; if {$sz} { font configure $f -size $sz }
    }
    set ::P $::pal($theme)
    draw_images; make_theme
    set ::page scan; set ::cur ""; set ::flt ""; set ::logs {}
    menu .ctx -tearoff 0

    # Sol menü
    ttk::frame .side -style Side.TFrame -padding [px 12]
    ttk::label .side.logo -style Side.TLabel -image logo -compound left -text "  Kamera Bul" -font H2 -padding [list [px 4] [px 6] 0 [px 18]]
    pack .side.logo -fill x
    foreach p {scan log room help} {
        ttk::radiobutton .side.$p -style N.TRadiobutton -image i.$p -compound left -variable ::page -value $p -command show_page
        pack .side.$p -fill x -pady [px 2]
    }
    ttk::button .side.lang -style N.TButton -image i.lang -compound left -command {act lang}
    ttk::button .side.theme -style N.TButton -image i.theme -compound left -command {act theme}
    pack .side.lang .side.theme -side bottom -fill x -pady [px 2]
    pack .side -side left -fill y

    ttk::frame .main -padding [px 20]
    pack .main -side left -fill both -expand 1
    foreach p {scan log room help unplug} { ttk::frame .main.$p }

    build_room $roomsvg; build_scan; build_log; build_help; build_unplug
    ttk::label .toast -style Toast.TLabel
    colors
    show_page
    bind . <F5> {act scan}
    bind . <Escape> {act stop}
    wm protocol . WM_DELETE_WINDOW {act exit}
    wm deiconify .
}
proc show_page {} {
    foreach p {scan log room help unplug} { pack forget .main.$p }
    pack .main.$::page -fill both -expand 1
}
proc goto {p} { set ::page $p; show_page }

proc card {w {style card}} { ttk::frame $w -style $style.TFrame -padding [px 14]; return $w }
proc wrap {w label pad} { bind $w <Configure> +[list apply {{l p w} { $l configure -wraplength [expr {max(120, $w - $p)}] }} $label [px $pad] %w] }

proc table {f cols h style} {
    set t $f.t; set ids {}
    foreach {c w} $cols { if {$c ne "#0"} { lappend ids $c } }
    ttk::treeview $t -style $style -columns $ids -show [expr {"#0" in $cols ? {tree headings} : "headings"}] -height $h -selectmode browse -yscrollcommand [list $f.s set]
    ttk::scrollbar $f.s -command [list $t yview]
    foreach {c w} $cols { $t column $c -width [px $w] -minwidth [px 60] -stretch [expr {$c in {#0 info}}] -anchor w; $t heading $c -anchor w }
    pack $f.s -side right -fill y; pack $t -fill both -expand 1
    return $t
}

proc build_scan {} {
    set f .main.scan
    ttk::frame $f.top
    ttk::label $f.top.l -style Soft.TLabel
    set ::net $f.top.net
    ttk::combobox $::net -state readonly -width 28
    bind $::net <<ComboboxSelected>> {%W selection clear}
    ttk::button $f.top.r -style Ic.Pg.S.TButton -image i.refresh -command {act nets}
    ttk::button $f.top.save -style Pg.S.TButton -command {act save}
    ttk::button $f.top.copy -style Pg.S.TButton -command {act copy}
    ttk::button $f.top.go -style Pg.P.TButton -command {act toggle}
    pack $f.top.l -side left -padx [list 0 [px 8]]
    pack $::net -side left; pack $f.top.r -side left -padx [px 6]
    pack $f.top -fill x -pady [list 0 [px 14]]

    set b [card $f.ban info]
    ttk::label $b.i -image r.info -style info.TLabel
    ttk::label $b.h -style info.H.TLabel; ttk::label $b.p -style info.TLabel -justify left
    ttk::progressbar $b.b -style info.Horizontal.TProgressbar -maximum 100
    grid $b.i -row 0 -column 0 -rowspan 2 -sticky n -padx [list [px 4] [px 14]] -pady [px 2]
    grid $b.h -row 0 -column 1 -sticky w; grid $b.p -row 1 -column 1 -sticky we -pady [list [px 3] 0]
    grid $b.b -row 2 -column 0 -columnspan 2 -sticky we -pady [list [px 12] [px 2]]
    grid columnconfigure $b 1 -weight 1
    wrap $b $b.p 90
    pack $b -fill x -pady [list 0 [px 14]]

    # Tarama yapılmadan önce
    set s [card $f.start]
    ttk::frame $s.c -style In.TFrame
    ttk::label $s.c.pic -style Card.TLabel -image room.s
    ttk::label $s.c.h -style TitleCard.TLabel; ttk::label $s.c.p -style SoftCard.TLabel -justify center -wraplength [px 480]
    ttk::button $s.c.go -style Big.P.TButton -command {act scan}
    ttk::label $s.c.n -style SoftCard.TLabel -justify center -wraplength [px 480]
    pack $s.c.pic -pady [list 0 [px 16]]; pack $s.c.h; pack $s.c.p -pady [px 8]; pack $s.c.go -pady [px 8]; pack $s.c.n -pady [px 6]
    place $s.c -relx .5 -rely .5 -anchor center

    # Tarama sonrası: solda liste, sağda seçili cihaz
    ttk::frame $f.res
    set l [card $f.res.l]; set d [card $f.res.d]
    set ::tv [table $l {#0 200 status 180 ip 125} 6 Treeview]
    bind $::tv <<TreeviewSelect>> {act select}
    bind $::tv <Double-1> {if {[%W identify row %x %y] ne ""} {act find}}
    foreach k [expr {[tk windowingsystem] eq "aqua" ? {2 3} : {3}}] {
        bind $::tv <Button-$k> {set i [%W identify row %x %y]; if {$i ne ""} {%W selection set [list $i]; act ctx %X %Y}}
    }
    ttk::frame $d.b -style In.TFrame
    ttk::button $d.b.find -style P.TButton -command {act find}; ttk::button $d.b.mine -style S.TButton -command {act mine}
    pack $d.b.find -side left -fill x -expand 1; pack $d.b.mine -side left -fill x -expand 1 -padx [list [px 8] 0]
    pack $d.b -side bottom -fill x -pady [list [px 10] 0]
    set ::tx [rich $d 38]
    pack $d -side right -fill y -padx [list [px 14] 0]; pack $l -side left -fill both -expand 1
}
proc rich {f width} {
    set t $f.x
    text $t -width $width -height 5 -wrap word -relief flat -borderwidth 0 -highlightthickness 0 -font TkDefaultFont -padx [px 6] -pady [px 4] -state disabled -cursor arrow -yscrollcommand [list $f.xs set]
    ttk::scrollbar $f.xs -command [list $t yview]
    pack $f.xs -side right -fill y; pack $t -fill both -expand 1
    $t tag configure h -font H1 -spacing3 [px 2]
    foreach k {camera suspect unknown safe} { $t tag configure $k -font B -spacing3 [px 8] }
    $t tag configure b -font B -spacing1 [px 14] -spacing3 [px 2]
    $t tag configure p -spacing1 [px 7]
    $t tag configure tech -spacing1 [px 1]
    $t tag configure k -spacing1 [px 5] -tabs [px 110] -lmargin2 [px 110]
    return $t
}

proc build_log {} {
    set f .main.log
    ttk::label $f.h -style Title.TLabel; ttk::label $f.p -style Soft.TLabel -justify left
    pack $f.h -anchor w; pack $f.p -fill x -pady [list [px 4] [px 12]]; wrap $f $f.p 10
    ttk::frame $f.f
    ttk::label $f.f.l -style Soft.TLabel; ttk::entry $f.f.e -textvariable ::flt -width 30
    ttk::button $f.f.c -style Pg.S.TButton -command {set ::flt ""}
    pack $f.f.l $f.f.e $f.f.c -side left -padx [list 0 [px 8]]
    pack $f.f -fill x -pady [list 0 [px 12]]
    pack [card $f.c] -fill both -expand 1
    set ::lg [table $f.c {time 120 ip 130 proto 90 info 480} 8 Log.Treeview]
    trace add variable ::flt write {apply {{args} {log_redraw}}}
}

proc build_room {roomsvg} {
    set f .main.room
    set iw [px 400]; set k [expr {$iw / 640.0}]
    image create photo room -data $roomsvg -format [list svg -scaletowidth $iw]
    image create photo room.s -data $roomsvg -format [list svg -scaletowidth [px 300]]
    ttk::label $f.h -style Title.TLabel; ttk::label $f.p -style Soft.TLabel -justify left
    pack $f.h -anchor w; pack $f.p -fill x -pady [list [px 4] [px 12]]; wrap $f $f.p 10
    set c [card $f.c]; pack $c -fill both -expand 1
    ttk::frame $c.a -style In.TFrame; pack $c.a -side left -anchor n -padx [list [px 4] [px 20]] -pady [px 4]
    set ::rc $c.a.c
    canvas $::rc -width $iw -height [expr {round(400*$k)}] -highlightthickness 0
    $::rc create image 0 0 -image room -anchor nw
    set n 0
    foreach {x y} {318 40 82 44 214 120 566 150 478 214 89 232 372 322 62 196 604 60} {
        incr n; set x [expr {$x*$k}]; set y [expr {$y*$k}]; set r [px 11]
        $::rc create oval [expr {$x-$r}] [expr {$y-$r}] [expr {$x+$r}] [expr {$y+$r}] -fill #c9241a -outline white -width 2 -tags o$n
        $::rc create text $x $y -text $n -fill white -font B
    }
    ttk::label $c.a.n -style TitleCard.TLabel
    pack $::rc; pack $c.a.n -anchor w -pady [px 14]
    set ::rl $c.l
    ttk::frame $::rl -style In.TFrame; pack $::rl -side left -fill both -expand 1 -anchor n
    for {set i 1} {$i <= 9} {incr i} {
        set ::ck$i 0; set r $::rl.f$i
        ttk::frame $r -style In.TFrame
        ttk::checkbutton $r.c -variable ::ck$i -command [list spot $i]
        ttk::label $r.t -style Card.TLabel -justify left -cursor hand2
        bind $r.t <Button-1> [list $r.c invoke]
        pack $r.c -side left -anchor n -padx [list 0 [px 10]]; pack $r.t -side left -fill x -expand 1
        pack $r -fill x -pady [px 7]
        wrap $::rl $r.t 50
    }
}
proc spot {i} {
    if {$i} { $::rc itemconfigure o$i -fill [expr {[set ::ck$i] ? "#5a6d75" : "#c9241a"}] }
    set n 0; for {set j 1} {$j <= 9} {incr j} { incr n [set ::ck$j] }
    .main.room.c.a.n configure -text [format $::L(room_n) $n]
}

proc build_help {} {
    set f .main.help
    ttk::label $f.h -style Title.TLabel; pack $f.h -anchor w -pady [list 0 [px 12]]
    pack [card $f.c] -fill both -expand 1
    set ::ht [rich $f.c 60]
}

proc build_unplug {} {
    set f .main.unplug
    ttk::frame $f.t
    ttk::button $f.t.b -style Pg.S.TButton -image i.back -compound left -command {act upclose}
    ttk::label $f.t.d -style Soft.TLabel
    pack $f.t.b -side left; pack $f.t.d -side left -padx [px 14]; pack $f.t -fill x -pady [list 0 [px 14]]
    pack [card $f.c] -fill both -expand 1
    set c $f.c.m; ttk::frame $c -style In.TFrame; place $c -relx .5 -rely .45 -anchor center
    ttk::frame $c.s -style In.TFrame
    foreach i {1 2 3} {
        ttk::label $c.s.$i -style Card.TLabel -image st.$i.0 -compound left
        pack $c.s.$i -side left -padx [px 12]
    }
    ttk::label $c.h -style TitleCard.TLabel -justify center -anchor center -wraplength [px 560]
    ttk::label $c.p -style SoftCard.TLabel -justify center -anchor center -wraplength [px 520]
    ttk::progressbar $c.b -style info.Horizontal.TProgressbar -mode indeterminate -length [px 360]
    ttk::button $c.go -style Big.P.TButton
    pack $c.s -pady [list 0 [px 34]]; pack $c.h; pack $c.p -pady [px 12]
}

# ---------- Go'nun çağırdıkları ----------
proc labels {args} {
    array set ::L $args
    foreach {w k} {
        .side.scan nav_scan .side.log tab_log .side.room tab_room .side.help help .side.lang otherlang .side.theme theme
        .main.scan.top.l net .main.scan.top.copy copy .main.scan.top.save save .main.scan.res.d.b.find find
        .main.scan.start.c.h start_h .main.scan.start.c.p ready_p .main.scan.start.c.go start_b .main.scan.start.c.n start_n
        .main.log.h tab_log .main.log.p log_p .main.log.f.l filter .main.log.f.c clear
        .main.room.h room_h .main.room.p room_p .main.help.h help .main.unplug.t.b back
    } { $w configure -text [expr {[string match .side.* $w] ? "  $::L($k)" : $::L($k)}] }
    .main.unplug.t.b configure -text " $::L(back)"
    foreach {c k} {#0 c_name status c_status ip c_ip} { $::tv heading $c -text $::L($k) -command [list sortby $c] }
    foreach c {time ip proto info} { $::lg heading $c -text $::L(c_$c) }
    for {set i 1} {$i <= 9} {incr i} { $::rl.f$i.t configure -text "$i. $::L(s$i)" }
    foreach i {1 2 3} { .main.unplug.c.m.s.$i configure -text "  $::L(step$i)" }
    .ctx delete 0 end
    foreach {k a} {find find mine mine copyip copyip} { .ctx add command -label $::L($k) -command [list act $a] }
    spot 0
    rich_set $::ht b $::L(version) p $::L(about_p) b $::L(do_t) p $::L(do) b $::L(keys_t) p $::L(keys)
}
proc rich_set {t args} {
    $t configure -state normal; $t delete 1.0 end
    foreach {tag s} $args { $t insert end "$s\n" $tag }
    $t configure -state disabled
}
proc nets {cur args} { $::net configure -values $args; if {[llength $args]} {$::net current $cur} else {$::net set ""} }
proc netidx {} { $::net current }

# view: start (henüz tarama yok) veya res (liste)
proc banner {kind h p progress} {
    set b .main.scan.ban
    $b configure -style $kind.TFrame
    $b.i configure -style $kind.TLabel -image r.$kind
    $b.h configure -style $kind.H.TLabel -text $h
    $b.p configure -style $kind.TLabel -text $p
    if {$progress eq ""} { grid remove $b.b } else { grid $b.b; $b.b configure -value $progress }
}
proc view {v} {
    set t .main.scan.top
    if {$v eq "start"} { pack forget $t.go $t.save $t.copy } else { pack $t.go $t.save $t.copy -side right -padx [list [px 8] 0] }
    if {$v eq "start"} { pack forget .main.scan.res .main.scan.ban; pack .main.scan.start -fill both -expand 1 } else {
        pack forget .main.scan.start
        pack .main.scan.ban -fill x -pady [list 0 [px 14]] -after .main.scan.top
        pack .main.scan.res -fill both -expand 1
    }
}
proc enable {w on} { $w state [expr {$on ? "!disabled" : "disabled"}] }
proc buttons {canscan running find mine report minelabel golabel} {
    set f .main.scan
    $f.top.go configure -text $golabel -style [expr {$running ? "Pg.S.TButton" : "Pg.P.TButton"}]
    enable $f.top.go [expr {$canscan || $running}]; enable $f.start.c.go $canscan
    enable $f.top.r [expr {!$running}]; enable $::net [expr {!$running}]
    enable $f.res.d.b.find $find; enable $f.res.d.b.mine $mine
    $f.res.d.b.mine configure -text $minelabel
    foreach w [list $f.top.copy $f.top.save] { enable $w $report }
    .ctx entryconfigure 0 -state [expr {$find ? "normal" : "disabled"}]
    .ctx entryconfigure 1 -state [expr {$mine ? "normal" : "disabled"}] -label $minelabel
}

proc dev_clear {} { $::tv delete [$::tv children {}] }
proc dev_row {id ip level kind name status} {
    $::tv insert {} end -id $id -text "  $name" -image d.$level.$kind -values [list $status $ip]
    $::tv tag cell add s.$level [list [list $id status]]
}
proc dev_done {sel} {
    if {$::sortcol ne ""} { dosort }
    if {$sel ne "" && [$::tv exists $sel]} { $::tv selection set [list $sel]; $::tv see $sel }
}
proc selected {} { lindex [$::tv selection] 0 }
set sortcol ""; set sortdir -increasing
proc sortby {c} {
    if {$c eq $::sortcol} { set ::sortdir [expr {$::sortdir eq "-increasing" ? "-decreasing" : "-increasing"}] } else { set ::sortcol $c; set ::sortdir -increasing }
    dosort
}
proc dosort {} {
    set l {}
    foreach i [$::tv children {}] { lappend l [list [expr {$::sortcol eq "#0" ? [$::tv item $i -text] : [$::tv set $i $::sortcol]}] $i] }
    set n 0
    foreach x [lsort -dictionary $::sortdir -index 0 $l] { $::tv move [lindex $x 1] {} $n; incr n }
}
proc detail {args} { rich_set $::tx {*}$args }

proc log_clear {} { set ::logs {}; $::lg delete [$::lg children {}] }
proc log_show {r} {
    if {$::flt eq "" || [string first [string tolower $::flt] [string tolower $r]] >= 0} {
        $::lg insert {} end -values $r -tags [list [lindex $r 2]]; return 1
    }
    return 0
}
proc log_add {args} {
    lappend ::logs $args
    set bottom [expr {[lindex [$::lg yview] 1] >= 0.999}]
    if {[log_show $args] && $bottom} { $::lg yview moveto 1 }
}
proc log_redraw {} { $::lg delete [$::lg children {}]; foreach r $::logs { log_show $r } }

proc unplug {title h p btn bact busy step} {
    set c .main.unplug.c.m
    .main.unplug.t.d configure -text $title
    $c.h configure -text $h; $c.p configure -text $p
    foreach i {1 2 3} { $c.s.$i configure -image st.$i.[expr {$i <= $step}] }
    pack forget $c.go $c.b; $c.b stop
    if {$btn ne ""} { $c.go configure -text $btn -command [list act up $bact]; pack $c.go -pady [px 14] }
    if {$busy} { pack $c.b -pady [px 20]; $c.b start 12 }
}
proc unplug_close {} { .main.unplug.c.m.b stop; if {$::page eq "unplug"} { goto scan } }
proc toast {s} {
    catch { after cancel $::toastid }
    .toast configure -text $s; place .toast -relx .5 -rely 1 -y [px -24] -anchor s; raise .toast
    set ::toastid [after 2600 {place forget .toast}]
}
proc savefile {} { tk_getSaveFile -parent . -defaultextension .txt -initialfile kamera-bul-rapor.txt -filetypes {{Text .txt}} }
proc clip {s} { clipboard clear; clipboard append -- $s }
proc popup {x y} { tk_popup .ctx $x $y }
proc hwnd {} { update idletasks; wm frame . }
