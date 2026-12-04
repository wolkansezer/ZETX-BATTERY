//go:build windows

package main

import (
	"encoding/binary"
	"fmt"
	"image"
	"math"
	"os"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func init() { runtime.LockOSThread() }

const (
	wmScanDone = WM_APP + 1
	wmTray     = WM_APP + 2
	wmReport   = WM_APP + 3 // open "Çalışmayan cihazı bildir" (posted from the About dialog)
	timerTick  = 1

	idDevBase     = 1000
	idTaskbar     = 200
	idDesktop     = 201
	idClock       = 202
	idBackground  = 203
	idThrBase     = 210
	idNotifyFull  = 220
	idAutostart   = 230
	idRefresh     = 240
	idTestNotify  = 241
	idNotifyPopup = 242
	idNotifyWin   = 243
	idSoundOff    = 244
	idSoundChime  = 245
	idSoundSpeak  = 246
	idSizeBase    = 300
	idColorBase   = 400 // 400 default, 401 level, 402 rgb, 410+ fixed colors
	idEffectBase  = 430 // 430 none, 431 breath, 432 blink, 435 low only
	idAbout       = 250
	idDiag        = 251
	idReport      = 252
	idUpdate      = 253
	idCheckUpdate = 254
	idAutoUpdate  = 255
	idWhatsNew    = 256
	idG435        = 257
	idTrayMode    = 258
	idExit        = 260
	idUnsupported = 261
	idAllMonitors = 262
	idLangBase    = 270
)

var thresholds = []int{0, 10, 15, 20, 30}
var sizes = []float64{0.7, 0.8, 1.0, 1.25, 1.5, 1.75, 2.0}

type App struct {
	hwnd          uintptr
	fsMon         uintptr   // monitor covered by a full-screen window, 0 when none
	extra         []uintptr // bars on the other monitors' taskbars
	extraSig      string
	hinst         uintptr
	s             Settings
	fs            *fontSet
	mu            sync.Mutex
	pendingDevs   []Device
	pendingOff    []string
	hasPending    bool
	all           []Device // all detected (incl. hidden)
	shown         []Device
	refresh       chan struct{}
	lowN, critN   map[string]bool
	fullN         map[string]bool
	traySlots     []traySlot
	msgTaskbar    uint32
	zHooks        []uintptr
	zHookCb       uintptr
	raiseLeft     int
	lastSig       string
	hidden        bool
	exTransp      bool
	scannedOnce   bool
	light         bool
	traySig       string
	toastHwnd     uintptr
	update        *updateInfo // newer release found by the update check
	manualCheck   bool
	updateErr     bool
	pendingAction func() // what a click on the next notification opens
	toastCur      func()
	balloonCur    func()
	toastImg      *image.RGBA
	toastStart    time.Time
	toastAlpha    float64
}

var app *App

func main() {
	setLang(loadSettings().Lang)
	name := u16("Local\\ZETXBatteryInstance")
	h, _, err := pCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h != 0 && err == windows.ERROR_ALREADY_EXISTS {
		msgBox(T("ZETX BATTERY zaten çalışıyor. Sistem tepsisindeki (saatin yanındaki) pil simgesine sağ tıklayın."), appName, MB_ICONINFORMATION)
		return
	}
	enableVisualStyles()
	if pSetProcessDpiAwarenessCtx.Find() == nil {
		pSetProcessDpiAwarenessCtx.Call(^uintptr(3)) // PER_MONITOR_AWARE_V2 (-4)
	} else {
		pSetProcessDPIAware.Call()
	}

	_, statErr := os.Stat(settingsPath())
	firstRun := statErr != nil

	app = &App{
		s:       loadSettings(),
		fs:      loadFonts(),
		refresh: make(chan struct{}, 1),
		lowN:    map[string]bool{}, critN: map[string]bool{}, fullN: map[string]bool{},
		light: lightTheme(),
	}
	app.hinst, _, _ = pGetModuleHandleW.Call(0)
	if firstRun {
		if !installedBySetup() { // the setup program already applied the user's autostart choice
			setAutostart(true)
		}
		app.s.save()
	}
	app.createWindow()
	app.installZHooks()
	app.addTray()
	pSetTimer.Call(app.hwnd, timerTick, 1000, 0)
	app.syncAnim()
	g435ACBPaused.Store(app.s.NoG435)
	go app.scanLoop()
	app.render(true)
	g435ACBPaused.Store(app.s.NoG435)
	go app.updateLoop()
	app.showWhatsNew(firstRun)
	if firstRun {
		app.balloon(T("ZETX BATTERY çalışıyor"), T("Pil yüzdeleri görev çubuğunda, saatin solunda görünür. Ayarlar için tepsideki pil simgesine sağ tıklayın."), NIIF_INFO)
	}

	var m MSG
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	app.removeZHooks()
	app.removeTray()
}

// ---------------- window ----------------

func (a *App) createWindow() {
	cls := u16("ZETXBatteryBar")
	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		LpfnWndProc:   syscall.NewCallback(wndProc),
		HInstance:     a.hinst,
		LpszClassName: cls,
	}
	wc.HIcon, _, _ = pLoadIconW.Call(a.hinst, uintptr(unsafe.Pointer(u16("APP"))))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	ex := uintptr(WS_EX_LAYERED | WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE)
	a.hwnd, _, _ = pCreateWindowExW.Call(ex, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16(appName))),
		WS_POPUP, 0, 0, 10, 10, 0, 0, a.hinst, 0)
	a.msgTaskbar = registerMsg("TaskbarCreated")
	a.applyClickThrough()
	pShowWindow.Call(a.hwnd, SW_SHOWNOACTIVATE)
}

func registerMsg(s string) uint32 {
	r, _, _ := pRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(u16(s))))
	return uint32(r)
}

// The bar used to let clicks through in taskbar mode (the menu lived on the tray icon).
// Now the bar takes its own right click, so it is never click-through.
func (a *App) applyClickThrough() {
	want := false
	ex, _, _ := pGetWindowLongPtrW.Call(a.hwnd, ^uintptr(19))
	if want {
		ex |= WS_EX_TRANSPARENT
	} else {
		ex &^= WS_EX_TRANSPARENT
	}
	pSetWindowLongPtrW.Call(a.hwnd, ^uintptr(19), ex) // GWL_EXSTYLE = -20
	a.exTransp = want
}

func wndProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	a := app
	if a != nil && hwnd == a.toastHwnd && hwnd != 0 {
		switch msg {
		case WM_TIMER:
			a.toastStep()
			return 0
		case WM_LBUTTONUP:
			a.hideToast()
			if f := a.toastCur; f != nil {
				a.toastCur = nil
				f()
			}
			return 0
		case WM_RBUTTONUP:
			a.hideToast()
			return 0
		case WM_NCHITTEST:
			return 1 // HTCLIENT
		}
		r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wp, lp)
		return r
	}
	switch msg {
	case WM_TIMER:
		if wp == timerRaise {
			a.onRaiseTick()
		} else if wp == timerAnim {
			a.render(false)
		} else {
			a.onTick()
		}
		return 0
	case wmReport:
		if wp == 1 {
			a.unsupportedDialog()
		} else {
			a.reportDialog()
		}
		return 0
	case wmScanDone:
		a.onScanDone()
		return 0
	case wmUpdate:
		a.onUpdateMsg()
		return 0
	case wmTray:
		switch uint32(lp & 0xFFFF) {
		case 0x0405: // NIN_BALLOONUSERCLICK
			if f := a.balloonCur; f != nil {
				a.balloonCur = nil
				f()
			}
		case WM_RBUTTONUP, WM_LBUTTONUP, WM_CONTEXTMENU:
			a.showMenu()
		}
		return 0
	case WM_NCHITTEST:
		if a.s.Mode == "desktop" {
			return HTCAPTION
		}
	case WM_NCRBUTTONUP, WM_RBUTTONUP:
		a.showMenu()
		return 0
	case 0x020A: // WM_MOUSEWHEEL: resize in desktop mode
		if a.s.Mode == "desktop" {
			delta := int16(wp >> 16)
			i := 0
			for j, sz := range sizes {
				if sz == a.s.Size {
					i = j
				}
			}
			if delta > 0 && i < len(sizes)-1 {
				i++
			} else if delta < 0 && i > 0 {
				i--
			}
			a.s.Size = sizes[i]
			a.s.save()
			a.render(true)
		}
		return 0
	case WM_EXITSIZEMOVE:
		r := getRect(hwnd)
		a.s.X, a.s.Y, a.s.HasPos = r.Left, r.Top, true
		a.s.save()
		return 0
	case 0x0219: // WM_DEVICECHANGE: a receiver, cable or Bluetooth device was added/removed
		select {
		case a.refresh <- struct{}{}:
		default:
		}
		return 1
	case WM_SETTINGCHANGE, WM_DISPLAYCHANGE, WM_DPICHANGED:
		a.light = lightTheme()
		a.updateTray()
		a.render(true)
	case WM_DESTROY:
		pPostQuitMessage.Call(0)
		return 0
	}
	if a != nil && msg == a.msgTaskbar && msg != 0 {
		for _, sl := range a.traySlots {
			if sl.icon != 0 {
				pDestroyIcon.Call(sl.icon)
			}
		}
		a.traySlots = nil
		a.updateTray()
		a.reinstallZHooks()
		a.render(true)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wp, lp)
	return r
}

func (a *App) onTick() {
	a.render(false)
	a.ensureAboveTaskbar()
}

// fullscreenActive reports whether a game/video covers the whole monitor.
// fullscreenMonitor is the monitor a full-screen window (a game, a video) covers, 0 when none.
func (a *App) fullscreenMonitor() uintptr {
	fg, _, _ := pGetForegroundWindow.Call()
	if fg == 0 || fg == a.hwnd {
		return 0
	}
	for _, h := range a.extra {
		if fg == h {
			return 0
		}
	}
	switch windowClass(fg) {
	case "Progman", "WorkerW", "Shell_TrayWnd", "Shell_SecondaryTrayWnd", "NotifyIconOverflowWindow", "Windows.UI.Core.CoreWindow":
		return 0
	}
	r := getRect(fg)
	mon, _, _ := pMonitorFromWindow.Call(fg, MONITOR_DEFAULTTONEAREST)
	mi := MONITORINFO{CbSize: uint32(unsafe.Sizeof(MONITORINFO{}))}
	pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	m := mi.RcMonitor
	if r.Left <= m.Left && r.Top <= m.Top && r.Right >= m.Right && r.Bottom >= m.Bottom {
		return mon
	}
	return 0
}

func (a *App) fullscreenActive() bool { return a.fullscreenMonitor() != 0 }

// primaryMonitor is the monitor the main bar sits on (the main taskbar's in taskbar mode).
func (a *App) primaryMonitor() uintptr {
	h := a.hwnd
	if a.s.Mode == "taskbar" {
		if tb, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(u16("Shell_TrayWnd"))), 0); tb != 0 {
			h = tb
		}
	}
	mon, _, _ := pMonitorFromWindow.Call(h, MONITOR_DEFAULTTONEAREST)
	return mon
}

func (a *App) dpiScale() float64 {
	if pGetDpiForWindow.Find() == nil {
		if d, _, _ := pGetDpiForWindow.Call(a.hwnd); d > 0 {
			return float64(d) / 96
		}
	}
	return 1
}

func (a *App) taskbarEmpty() bool {
	return a.s.Mode == "taskbar" && len(a.shown) == 0 && !a.s.ShowClock
}

func (a *App) needsTray() bool {
	return a.s.Mode == "tray" || a.taskbarEmpty()
}

func (a *App) render(force bool) {
	if a.s.Mode == "tray" || a.taskbarEmpty() {
		if !a.hidden {
			pShowWindow.Call(a.hwnd, SW_HIDE)
			a.hidden = true
		}
		a.hideExtras()
		return
	}
	// A full-screen game or video hides the bar only on its own monitor.
	a.fsMon = a.fullscreenMonitor()
	if a.fsMon != 0 && a.fsMon == a.primaryMonitor() {
		if !a.hidden {
			pShowWindow.Call(a.hwnd, SW_HIDE)
			a.hidden = true
		}
		if a.s.Mode == "taskbar" {
			a.renderExtras(force, a.extraOpts())
		} else {
			a.hideExtras()
		}
		return
	}
	if a.hidden {
		pShowWindow.Call(a.hwnd, SW_SHOWNOACTIVATE)
		a.hidden = false
		force = true
	}

	mode := a.s.Mode
	var height int
	var scale float64
	var x, y int32
	tb, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(u16("Shell_TrayWnd"))), 0)
	var tbR, trayR RECT
	horizontal := false
	if mode == "taskbar" && tb != 0 {
		tbR = getRect(tb)
		tray, _, _ := pFindWindowExW.Call(tb, 0, uintptr(unsafe.Pointer(u16("TrayNotifyWnd"))), 0)
		if tray != 0 {
			trayR = getRect(tray)
		} else {
			trayR = RECT{Left: tbR.Right - 200}
		}
		horizontal = tbR.Right-tbR.Left > tbR.Bottom-tbR.Top
	}
	if mode == "taskbar" && horizontal {
		height = int(tbR.Bottom - tbR.Top)
		scale = float64(height) / 40
		if scale < 0.75 {
			scale = 0.75
		}
		if scale > a.dpiScale()*1.25 {
			scale = a.dpiScale()
		}
		scale *= a.s.Size
		limit := 25.0
		if a.s.ShowClock {
			limit = 30
		}
		if maxS := float64(height) / limit; scale > maxS { // keep icons inside the taskbar
			scale = maxS
		}
	} else {
		scale = a.dpiScale() * a.s.Size
		height = int(40 * scale)
	}
	opts := renderOpts{
		Height: height, Scale: scale, Light: a.light,
		Bg:        mode == "desktop" && a.s.Background,
		Shadow:    mode == "desktop" && !a.s.Background,
		Clock:     a.s.ShowClock,
		Threshold: a.s.Threshold,
		ColorMode: a.s.ColorMode, Color: a.s.Color,
		Effect: a.s.Effect, EffectLow: a.s.EffectLow,
	}
	if a.s.animating() {
		opts.Phase = math.Round(time.Since(animStart).Seconds()*20) / 20
	}
	a.renderExtras(force, opts)
	sig := fmt.Sprintf("%v|%v|%d|%v|%d,%d,%d,%d|%d", opts, a.shown, time.Now().Minute(), mode, tbR.Left, tbR.Top, trayR.Left, tbR.Bottom, a.s.X)
	if !force && sig == a.lastSig {
		return
	}
	a.lastSig = sig
	img := renderBar(a.fs, a.shown, opts)
	if mode == "taskbar" {
		// Fully transparent pixels of a layered window let clicks through to the taskbar;
		// alpha 1 is invisible but makes the whole bar answer the right click.
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] == 0 {
				img.Pix[i] = 1
			}
		}
	}
	w := int32(img.Rect.Dx())
	if mode == "taskbar" && horizontal {
		x = trayR.Left - w - int32(2*scale)
		y = tbR.Top
	} else {
		if a.s.HasPos && mode == "desktop" {
			x, y = a.s.X, a.s.Y
		} else {
			mon, _, _ := pMonitorFromPoint.Call(0, MONITOR_DEFAULTTONEAREST)
			mi := MONITORINFO{CbSize: uint32(unsafe.Sizeof(MONITORINFO{}))}
			pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
			x = mi.RcWork.Right - w - int32(12*scale)
			y = mi.RcWork.Bottom - int32(height) - int32(12*scale)
		}
	}
	a.present(img, x, y)
}

func (a *App) present(img *image.RGBA, x, y int32) { a.presentOn(a.hwnd, img, x, y, 255) }

func (a *App) presentOn(hwnd uintptr, img *image.RGBA, x, y int32, alpha byte) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	screen, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, screen)
	mem, _, _ := pCreateCompatibleDC.Call(screen)
	defer pDeleteDC.Call(mem)
	bmp, bits := dib(screen, w, h, img)
	if bmp == 0 {
		return
	}
	_ = bits
	old, _, _ := pSelectObject.Call(mem, bmp)
	pt := POINT{x, y}
	sz := SIZE{int32(w), int32(h)}
	src := POINT{}
	blend := BLENDFUNCTION{AC_SRC_OVER, 0, alpha, AC_SRC_ALPHA}
	pUpdateLayeredWindow.Call(hwnd, screen, uintptr(unsafe.Pointer(&pt)), uintptr(unsafe.Pointer(&sz)), mem,
		uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&blend)), ULW_ALPHA)
	pSelectObject.Call(mem, old)
	pDeleteObject.Call(bmp)
}

// dib creates a 32bpp top-down DIB section holding premultiplied BGRA pixels.
func dib(hdc uintptr, w, h int, img *image.RGBA) (uintptr, unsafe.Pointer) {
	bi := BITMAPINFOHEADER{BiSize: 40, BiWidth: int32(w), BiHeight: -int32(h), BiPlanes: 1, BiBitCount: 32}
	var bits unsafe.Pointer
	bmp, _, _ := pCreateDIBSection.Call(hdc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		return 0, nil
	}
	dst := unsafe.Slice((*byte)(bits), w*h*4)
	for i := 0; i < w*h; i++ {
		p := img.Pix[i*4 : i*4+4]
		dst[i*4], dst[i*4+1], dst[i*4+2], dst[i*4+3] = p[2], p[1], p[0], p[3]
	}
	return bmp, bits
}

// ---------------- scanning ----------------

// scanLoop: full scan (all sources) every Interval seconds or on device change;
// Logitech HID++ devices are re-read every 2 seconds over the open connections.
func (a *App) scanLoop() {
	mon := newLgMonitor()
	ss := newSsMonitor()
	go ghub.run()
	var other []Device
	var lastFull time.Time
	tick := 0
	for {
		tick++
		a.mu.Lock()
		interval := time.Duration(a.s.Interval) * time.Second
		a.mu.Unlock()
		if lastFull.IsZero() || time.Since(lastFull) >= interval {
			other = safeFull(mon, ss, other)
			lastFull = time.Now()
		} else {
			safePoll(mon)
			if tick%5 == 0 { // other brands' receivers: every 10 s is plenty and keeps the link quiet
				safeSSPoll(ss)
			}
		}
		lg, _ := mon.devices()
		ssd, _ := ss.devices()
		devs := append(append(append([]Device{}, lg...), ssd...), other...)
		devs = applyGHub(devs)
		sortDevices(devs)
		a.mu.Lock()
		a.pendingDevs, a.pendingOff, a.hasPending = devs, nil, true
		a.mu.Unlock()
		pPostMessageW.Call(a.hwnd, wmScanDone, 0, 0)
		select {
		case <-time.After(2 * time.Second):
		case <-a.refresh:
			time.Sleep(1200 * time.Millisecond) // let Windows finish installing the new device
			// Bluetooth devices reconnecting cause bursts of device-change messages: scan at
			// most every 10 s because of them.
			if time.Since(lastFull) >= 10*time.Second {
				lastFull = time.Time{}
			} else {
				lastFull = time.Now().Add(-interval + 10*time.Second - time.Since(lastFull))
			}
		}
	}
}

func safeSSPoll(ss *ssMonitor) {
	defer func() { recover() }()
	ss.poll(false)
}

func safeFull(mon *lgMonitor, ss *ssMonitor, prev []Device) (out []Device) {
	defer func() {
		if r := recover(); r != nil {
			logf("tarama hatasi: %v", r)
			out = prev
		}
	}()
	return FullScan(mon, ss)
}

func safePoll(mon *lgMonitor) {
	defer func() { recover() }()
	mon.poll()
}

func (a *App) onScanDone() {
	a.mu.Lock()
	if !a.hasPending {
		a.mu.Unlock()
		return
	}
	devs, off := a.pendingDevs, a.pendingOff
	a.hasPending = false
	a.mu.Unlock()

	now := time.Now()
	dirty := false
	for _, d := range devs {
		if !d.Online || d.Percent < 0 {
			continue
		}
		old, ok := a.s.Cache[d.Key]
		if !ok || old.Percent != d.Percent || old.Name != d.Name || old.Kind != d.Kind || now.Sub(old.Seen) > 10*time.Minute {
			a.s.Cache[d.Key] = CachedDev{Name: d.Name, Kind: d.Kind, Percent: d.Percent, Seen: now}
			dirty = true
		}
	}
	for i := range devs {
		d := &devs[i]
		if d.Online {
			continue
		}
		if c, ok := a.s.Cache[d.Key]; ok && now.Sub(c.Seen) < 14*24*time.Hour {
			d.Percent, d.Name = c.Percent, c.Name
			if c.Kind != KindOther {
				d.Kind = c.Kind
			}
		}
	}
	_ = off
	// A mouse plugged in with its charging cable shows up as a wired device; hide its sleeping receiver slot.
	norm := func(s string) string { return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(s)), "logitech ") }
	online := map[string]bool{}
	for _, d := range devs {
		if d.Online {
			online[norm(d.Name)] = true
		}
	}
	kept := devs[:0]
	for _, d := range devs {
		if !d.Online && online[norm(d.Name)] {
			continue
		}
		kept = append(kept, d)
	}
	devs = kept
	// stable order: kind, then key
	for i := 1; i < len(devs); i++ {
		for j := i; j > 0 && (devs[j].Kind < devs[j-1].Kind || (devs[j].Kind == devs[j-1].Kind && devs[j].Key < devs[j-1].Key)); j-- {
			devs[j], devs[j-1] = devs[j-1], devs[j]
		}
	}
	a.all = devs
	a.rebuildShown()
	if dirty {
		a.s.save()
	}
	a.checkAlerts()
	wantTray := a.needsTray()
	if sig := fmt.Sprintf("%v|%v|%d|%v", a.shown, a.light, a.s.Threshold, wantTray); sig != a.traySig || (wantTray && len(a.traySlots) == 0) || (!wantTray && len(a.traySlots) > 0) {
		a.traySig = sig
		a.syncTray()
	}
	a.render(false)
	a.ensureAboveTaskbar()
}

func (a *App) rebuildShown() {
	var shown []Device
	count := map[Kind]int{}
	for _, d := range a.all {
		if !a.s.Hidden[d.Key] {
			count[d.Kind]++
		}
	}
	idx := map[Kind]int{}
	for _, d := range a.all {
		if a.s.Hidden[d.Key] {
			continue
		}
		d.Index = 0
		if count[d.Kind] > 1 {
			idx[d.Kind]++
			d.Index = idx[d.Kind]
		}
		shown = append(shown, d)
	}
	a.shown = shown
}

// ---------------- notifications ----------------

func (a *App) checkAlerts() {
	thr := a.s.Threshold
	for _, d := range a.shown {
		if !d.Online || d.Percent < 0 {
			continue
		}
		k := d.Key
		label := fmt.Sprintf("%s (%s)", d.Kind.Label(), trName(d.Name))
		if thr > 0 && !d.Charging && d.Percent <= thr {
			if !a.lowN[k] {
				a.lowN[k] = true
				a.notify(alert{level: alertLow, kind: d.Kind, title: fmt.Sprintf(T("Düşük pil: %s"), d.Kind.Label()),
					text:   fmt.Sprintf(T("%s şarjı %%%d seviyesine düştü. Lütfen şarja takın."), label, d.Percent),
					spoken: fmt.Sprintf(T("%s pili yüzde %d. Lütfen şarja takın."), d.Kind.Label(), d.Percent)})
			} else if d.Percent <= 5 && !a.critN[k] {
				a.critN[k] = true
				a.notify(alert{level: alertCritical, kind: d.Kind, title: T("Pil kritik seviyede!"),
					text:   fmt.Sprintf(T("%s şarjı %%%d. Cihaz birazdan kapanabilir."), label, d.Percent),
					spoken: fmt.Sprintf(T("Dikkat! %s pili yüzde %d, birazdan kapanabilir."), d.Kind.Label(), d.Percent)})
			}
		}
		if d.Charging || d.Percent > thr+5 {
			a.lowN[k], a.critN[k] = false, false
		}
		if a.s.NotifyFull && d.Charging && d.Percent >= 100 && !a.fullN[k] {
			a.fullN[k] = true
			a.notify(alert{level: alertFull, kind: d.Kind, title: T("Şarj tamamlandı"),
				text:   fmt.Sprintf(T("%s tam dolu (%%100). Şarjdan çıkarabilirsiniz."), label),
				spoken: fmt.Sprintf(T("%s şarjı doldu."), d.Kind.Label())})
		}
		if !d.Charging {
			a.fullN[k] = false
		}
	}
}

// ---------------- tray ----------------

type traySlot struct {
	uid  uint32
	icon uintptr
}

func (a *App) nidFor(uid uint32) NOTIFYICONDATAW {
	return NOTIFYICONDATAW{CbSize: uint32(unsafe.Sizeof(NOTIFYICONDATAW{})), HWnd: a.hwnd, UID: uid}
}

func (a *App) trayTip() string {
	var sb strings.Builder
	sb.WriteString(appName)
	if len(a.shown) == 0 {
		if a.scannedOnce || len(a.all) > 0 {
			sb.WriteString("\n" + T("Kablosuz cihaz bulunamadı"))
		} else {
			sb.WriteString("\n" + T("Cihazlar taranıyor…"))
		}
	}
	for _, d := range a.shown {
		val := pctStr(d.Percent)
		if d.Percent < 0 {
			val = T("pil bilgisi yok")
		}
		line := fmt.Sprintf("\n%s: %s", d.Kind.Label(), val)
		if d.Index > 0 {
			line = fmt.Sprintf("\n%s %d: %s", d.Kind.Label(), d.Index, val)
		}
		if d.Charging {
			line += " ⚡"
		}
		if !d.Online {
			line += " (" + T("uykuda") + ")"
		}
		sb.WriteString(line)
	}
	return sb.String()
}

func (a *App) deviceTrayTip(d Device) string {
	val := pctStr(d.Percent)
	if d.Percent < 0 {
		val = T("pil bilgisi yok")
	}
	name := trName(d.Name)
	if name == "" {
		name = d.Kind.Label()
	}
	line := fmt.Sprintf("%s (%s): %s", d.Kind.Label(), name, val)
	if d.Charging {
		line += " ⚡"
	}
	if !d.Online {
		line += " (" + T("uykuda") + ")"
	}
	return appName + "\n" + line
}

func (a *App) makeTrayIcon(kind Kind, pct int, isLow, charging, offline bool) uintptr {
	size := int(16*a.dpiScale() + 0.5) // small-icon size at the current DPI
	img := trayIconDevice(a.fs, size, kind, pct, isLow, charging, offline, a.light)
	screen, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, screen)
	color, _ := dib(screen, size, size, img)
	maskBits := make([]byte, ((size+15)/16)*2*size)
	mask, _, _ := pCreateBitmap.Call(uintptr(size), uintptr(size), 1, 1, uintptr(unsafe.Pointer(&maskBits[0])))
	ii := ICONINFO{FIcon: 1, HbmMask: mask, HbmColor: color}
	icon, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	pDeleteObject.Call(color)
	pDeleteObject.Call(mask)
	return icon
}

// Notification-area icons exist in "tray" mode (one per shown device, or a fallback icon when
// none is connected) and also when taskbar mode has no connected devices (so "Cihaz yok" does
// not occupy the taskbar).
func (a *App) syncTray() {
	if a.needsTray() {
		a.updateTray()
	} else if len(a.traySlots) > 0 {
		a.removeTray()
	}
}

func (a *App) addTray() {
	if !a.needsTray() {
		return
	}
	a.updateTray()
}

func (a *App) updateTray() {
	a.scannedOnce = true
	if !a.needsTray() {
		if len(a.traySlots) > 0 {
			a.removeTray()
		}
		return
	}
	type desiredSlot struct {
		kind     Kind
		pct      int
		isLow    bool
		charging bool
		offline  bool
		tip      string
	}
	var want []desiredSlot
	if len(a.shown) == 0 {
		want = append(want, desiredSlot{kind: KindOther, pct: -1, tip: a.trayTip()})
	} else {
		for _, d := range a.shown {
			low := a.s.Threshold > 0 && d.Percent >= 0 && d.Percent <= a.s.Threshold && !d.Charging
			want = append(want, desiredSlot{
				kind:     d.Kind,
				pct:      d.Percent,
				isLow:    low,
				charging: d.Charging,
				offline:  !d.Online,
				tip:      a.deviceTrayTip(d),
			})
		}
	}

	for i, w := range want {
		uid := uint32(i + 1)
		icon := a.makeTrayIcon(w.kind, w.pct, w.isLow, w.charging, w.offline)
		if i < len(a.traySlots) {
			old := a.traySlots[i].icon
			n := a.nidFor(uid)
			n.UFlags = NIF_ICON | NIF_TIP
			n.HIcon = icon
			copyU16(n.SzTip[:], w.tip)
			pShellNotifyIconW.Call(NIM_MODIFY, uintptr(unsafe.Pointer(&n)))
			a.traySlots[i] = traySlot{uid: uid, icon: icon}
			if old != 0 {
				pDestroyIcon.Call(old)
			}
		} else {
			n := a.nidFor(uid)
			n.UFlags = NIF_MESSAGE | NIF_ICON | NIF_TIP
			n.UCallbackMessage = wmTray
			n.HIcon = icon
			copyU16(n.SzTip[:], w.tip)
			if r, _, _ := pShellNotifyIconW.Call(NIM_ADD, uintptr(unsafe.Pointer(&n))); r != 0 {
				a.traySlots = append(a.traySlots, traySlot{uid: uid, icon: icon})
			} else if icon != 0 {
				pDestroyIcon.Call(icon)
			}
		}
	}
	if len(a.traySlots) > len(want) {
		for _, sl := range a.traySlots[len(want):] {
			n := a.nidFor(sl.uid)
			pShellNotifyIconW.Call(NIM_DELETE, uintptr(unsafe.Pointer(&n)))
			if sl.icon != 0 {
				pDestroyIcon.Call(sl.icon)
			}
		}
		a.traySlots = a.traySlots[:len(want)]
	}
}

func (a *App) removeTray() {
	for _, sl := range a.traySlots {
		n := a.nidFor(sl.uid)
		pShellNotifyIconW.Call(NIM_DELETE, uintptr(unsafe.Pointer(&n)))
		if sl.icon != 0 {
			pDestroyIcon.Call(sl.icon)
		}
	}
	a.traySlots = nil
}

// balloon needs a tray icon; without one the caller falls back to the on-screen popup.
func (a *App) balloon(title, text string, flags uint32) bool {
	if len(a.traySlots) == 0 {
		return false
	}
	n := a.nidFor(a.traySlots[0].uid)
	n.UFlags = NIF_INFO
	copyU16(n.SzInfoTitle[:], title)
	copyU16(n.SzInfo[:], text)
	n.DwInfoFlags = flags | NIIF_LARGE_ICON
	r, _, err := pShellNotifyIconW.Call(NIM_MODIFY, uintptr(unsafe.Pointer(&n)))
	if r == 0 {
		logf("Windows bildirimi gonderilemedi: %v", err)
	}
	return r != 0
}

// ---------------- menu ----------------

func appendItem(m uintptr, flags uintptr, id int, text string) {
	pAppendMenuW.Call(m, flags, uintptr(id), uintptr(unsafe.Pointer(u16(text))))
}

func check(b bool) uintptr {
	if b {
		return MF_CHECKED
	}
	return 0
}

func (a *App) showMenu() {
	m, _, _ := pCreatePopupMenu.Call()
	defer pDestroyMenu.Call(m)
	sep := func(menu uintptr) { pAppendMenuW.Call(menu, MF_SEPARATOR, 0, 0) }
	sub := func(menu, child uintptr, label string) {
		pAppendMenuW.Call(menu, MF_POPUP, child, uintptr(unsafe.Pointer(u16(label))))
	}

	a.mu.Lock()
	upd := a.update
	a.mu.Unlock()
	if upd != nil {
		appendItem(m, MF_STRING, idUpdate, fmt.Sprintf(T("★ Yeni sürüm var: v%s — yenilikler ve indir"), upd.Version))
		sep(m)
	}

	// Header: each shown device with its charge; clicking it reads the devices again.
	if len(a.shown) == 0 {
		appendItem(m, MF_STRING, idRefresh, T("Kablosuz cihaz bulunamadı"))
	}
	for _, d := range a.shown {
		state := pctStr(d.Percent)
		if d.Percent < 0 {
			state = T("pil bilgisi yok")
		}
		if d.Charging {
			state += ", " + T("şarj oluyor")
		}
		if !d.Online {
			state += " (" + T("uykuda") + ")"
		}
		appendItem(m, MF_STRING, idRefresh, fmt.Sprintf("%s · %s", trName(d.Name), state))
	}
	defaultIdx := uintptr(0)
	if upd != nil {
		defaultIdx = 2
	}
	pSetMenuDefaultItem.Call(m, defaultIdx, 1) // device header line in bold
	sep(m)

	where, _, _ := pCreatePopupMenu.Call()
	appendItem(where, MF_STRING|check(a.s.Mode == "taskbar"), idTaskbar, T("Görev çubuğunda (saatin solunda)"))
	appendItem(where, MF_STRING|check(a.s.Mode == "tray"), idTrayMode, T("Gizli simgelerde (^ menüsünde)"))
	appendItem(where, MF_STRING|check(a.s.Mode == "desktop"), idDesktop, T("Masaüstünde serbest (sürükleyerek taşınır)"))
	sep(where)
	bgFlags := uintptr(MF_STRING) | check(a.s.Background)
	if a.s.Mode != "desktop" {
		bgFlags |= MF_GRAYED
	}
	appendItem(where, bgFlags, idBackground, T("Masaüstünde koyu arka plan"))
	allFlags := uintptr(MF_STRING) | check(!a.s.OnlyPrimary)
	if a.s.Mode != "taskbar" {
		allFlags |= MF_GRAYED
	}
	appendItem(where, allFlags, idAllMonitors, T("Tüm monitörlerin görev çubuğunda göster"))
	sub(m, where, T("Nerede görünsün"))

	sizeMenu, _, _ := pCreatePopupMenu.Call()
	for i, sz := range sizes {
		label := fmt.Sprintf("%%%d", int(sz*100+0.5))
		if sz == 1 {
			label += " (" + T("normal") + ")"
		}
		appendItem(sizeMenu, MF_STRING|check(a.s.Size == sz), idSizeBase+i, label)
	}
	sub(m, sizeMenu, T("Boyut"))

	colMenu, _, _ := pCreatePopupMenu.Call()
	appendItem(colMenu, MF_STRING|check(a.s.ColorMode == ""), idColorBase, T("Varsayılan"))
	appendItem(colMenu, MF_STRING|check(a.s.ColorMode == "level"), idColorBase+1, T("Pil seviyesine göre (yeşil / sarı / kırmızı)"))
	appendItem(colMenu, MF_STRING|check(a.s.ColorMode == "rgb"), idColorBase+2, T("RGB renk döngüsü"))
	sep(colMenu)
	for i, c := range iconColors {
		appendItem(colMenu, MF_STRING|check(a.s.ColorMode == "custom" && a.s.Color == c.hex), idColorBase+10+i, T(c.name))
	}
	sep(colMenu)
	appendItem(colMenu, MF_STRING|check(a.s.Effect == ""), idEffectBase, T("Efekt yok"))
	appendItem(colMenu, MF_STRING|check(a.s.Effect == "breath"), idEffectBase+1, T("Nefes (yavaşça yanıp söner)"))
	appendItem(colMenu, MF_STRING|check(a.s.Effect == "blink"), idEffectBase+2, T("Yanıp sönme"))
	lowFlags := uintptr(MF_STRING) | check(a.s.EffectLow)
	if a.s.Effect == "" {
		lowFlags |= MF_GRAYED
	}
	appendItem(colMenu, lowFlags, idEffectBase+5, T("Efekt yalnızca pil düşükken"))
	if a.s.Mode == "tray" {
		appendItem(colMenu, MF_STRING|MF_GRAYED, 0, T("(Gizli simgelerde renkler görünmez)"))
	}
	sub(m, colMenu, T("Renk ve efekt"))

	thrMenu, _, _ := pCreatePopupMenu.Call()
	for i, t := range thresholds {
		label := T("Kapalı")
		if t > 0 {
			label = fmt.Sprintf(T("%%%d ve altında"), t)
		}
		appendItem(thrMenu, MF_STRING|check(a.s.Threshold == t), idThrBase+i, label)
	}
	sep(thrMenu)
	appendItem(thrMenu, MF_STRING|check(a.s.NotifyFull), idNotifyFull, T("Şarj dolunca da haber ver"))
	appendItem(thrMenu, MF_STRING|check(a.s.NotifyPopup), idNotifyPopup, T("Ekranın sağ altında kutu göster"))
	winFlags := uintptr(MF_STRING) | check(a.s.NotifyWindows)
	if a.s.Mode != "tray" {
		winFlags |= MF_GRAYED // Windows notifications need the tray icon
	}
	appendItem(thrMenu, winFlags, idNotifyWin, T("Windows bildirimi de gönder (gizli simgelerdeyken)"))
	sub(m, thrMenu, T("Düşük pil uyarısı"))

	sndMenu, _, _ := pCreatePopupMenu.Call()
	appendItem(sndMenu, MF_STRING|check(a.s.Sound == "none"), idSoundOff, T("Kapalı"))
	appendItem(sndMenu, MF_STRING|check(a.s.Sound == "chime"), idSoundChime, T("Uyarı sesi"))
	appendItem(sndMenu, MF_STRING|check(a.s.Sound == "speak"), idSoundSpeak, T("Sesli okuma"))
	sub(m, sndMenu, T("Uyarı sesi"))
	sep(m)

	appendItem(m, MF_STRING|check(autostartEnabled()), idAutostart, T("Windows açılınca başlasın"))

	more, _, _ := pCreatePopupMenu.Call()
	devMenu, _, _ := pCreatePopupMenu.Call()
	if len(a.all) == 0 {
		appendItem(devMenu, MF_STRING|MF_GRAYED, 2, T("Kablosuz cihaz bulunamadı"))
	}
	for i, d := range a.all {
		state := pctStr(d.Percent)
		if d.Percent < 0 {
			state = T("pil bilgisi yok")
		}
		appendItem(devMenu, MF_STRING|check(!a.s.Hidden[d.Key]), idDevBase+i, fmt.Sprintf("%s · %s · %s", d.Kind.Label(), trName(d.Name), state))
	}
	sub(more, devMenu, T("Gösterilen cihazlar"))
	appendItem(more, MF_STRING|check(a.s.ShowClock), idClock, T("Yanında saat ve tarih"))
	if g435ACBSeen.Load() {
		appendItem(more, MF_STRING|check(!a.s.NoG435), idG435, T("G435 pilini oku (okurken ses ~0,5 sn kesilir)"))
	}
	sep(more)
	appendItem(more, MF_STRING, idTestNotify, T("Uyarıyı dene"))
	appendItem(more, MF_STRING, idRefresh, T("Şimdi yenile"))
	appendItem(more, MF_STRING, idDiag, T("Tanılama raporunu aç"))
	appendItem(more, MF_STRING, idReport, T("Çalışmayan cihazı bildir..."))
	appendItem(more, MF_STRING, idUnsupported, T("Desteklenmeyen cihazlar"))
	uMenu, _, _ := pCreatePopupMenu.Call()
	appendItem(uMenu, MF_STRING, idCheckUpdate, T("Şimdi denetle"))
	appendItem(uMenu, MF_STRING|check(!a.s.NoUpdateCheck), idAutoUpdate, T("Yeni sürüm çıkınca bildir"))
	appendItem(uMenu, MF_STRING, idWhatsNew, T("Bu sürümdeki yenilikler"))
	sub(more, uMenu, fmt.Sprintf(T("Güncelleme (v%s)"), appVersion))
	appendItem(more, MF_STRING, idAbout, fmt.Sprintf(T("Hakkında (v%s)"), appVersion))
	langMenu, _, _ := pCreatePopupMenu.Call()
	appendItem(langMenu, MF_STRING|check(a.s.Lang == ""), idLangBase, T("Otomatik (Windows dili)"))
	for i, l := range languages {
		appendItem(langMenu, MF_STRING|check(a.s.Lang == l.code), idLangBase+1+i, l.native)
	}
	sub(m, langMenu, "Dil / Language")
	sub(m, more, T("Diğer"))
	sep(m)
	appendItem(m, MF_STRING, idExit, T("Kapat"))

	applyMenuTheme(a.light)

	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(a.hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(m, TPM_RIGHTBUTTON|TPM_RETURNCMD|TPM_BOTTOMALIGN, uintptr(pt.X), uintptr(pt.Y), 0, a.hwnd, 0)
	pPostMessageW.Call(a.hwnd, 0, 0, 0)
	a.onCommand(int(cmd))
}

func (a *App) onCommand(id int) {
	switch {
	case id == 0:
		return
	case id >= idDevBase && id < idDevBase+len(a.all):
		k := a.all[id-idDevBase].Key
		if a.s.Hidden[k] {
			delete(a.s.Hidden, k)
		} else {
			a.s.Hidden[k] = true
		}
		a.rebuildShown()
		a.updateTray()
	case id == idTaskbar:
		a.s.Mode = "taskbar"
		a.applyClickThrough()
		a.syncTray()
		a.ensureAboveTaskbar()
	case id == idTrayMode:
		a.s.Mode = "tray"
		a.applyClickThrough()
		a.syncTray()
	case id == idDesktop:
		a.s.Mode = "desktop"
		a.applyClickThrough()
		a.syncTray()
	case id == idColorBase:
		a.s.ColorMode = ""
	case id == idColorBase+1:
		a.s.ColorMode = "level"
	case id == idColorBase+2:
		a.s.ColorMode = "rgb"
	case id >= idColorBase+10 && id < idColorBase+10+len(iconColors):
		a.s.ColorMode, a.s.Color = "custom", iconColors[id-idColorBase-10].hex
	case id >= idEffectBase && id <= idEffectBase+2:
		a.s.Effect = []string{"", "breath", "blink"}[id-idEffectBase]
	case id == idEffectBase+5:
		a.s.EffectLow = !a.s.EffectLow
	case id >= idSizeBase && id < idSizeBase+len(sizes):
		a.s.Size = sizes[id-idSizeBase]
	case id == idClock:
		a.s.ShowClock = !a.s.ShowClock
		a.syncTray()
	case id == idBackground:
		a.s.Background = !a.s.Background
	case id >= idThrBase && id < idThrBase+len(thresholds):
		a.s.Threshold = thresholds[id-idThrBase]
		a.lowN, a.critN = map[string]bool{}, map[string]bool{}
		a.checkAlerts()
		a.updateTray()
	case id == idNotifyPopup:
		a.s.NotifyPopup = !a.s.NotifyPopup
		if !a.s.NotifyPopup && !a.s.NotifyWindows {
			a.s.NotifyWindows = true // keep at least one text notification
		}
	case id == idNotifyWin:
		a.s.NotifyWindows = !a.s.NotifyWindows
		if !a.s.NotifyPopup && !a.s.NotifyWindows {
			a.s.NotifyPopup = true
		}
	case id == idSoundOff:
		a.s.Sound = "none"
	case id == idSoundChime:
		a.s.Sound = "chime"
		playChime(alertInfo)
	case id == idSoundSpeak:
		a.s.Sound = "speak"
	case id == idNotifyFull:
		a.s.NotifyFull = !a.s.NotifyFull
	case id == idTestNotify:
		a.notify(alert{level: alertLow, kind: KindMouse, title: fmt.Sprintf(T("Düşük pil: %s"), KindMouse.Label()+" ("+T("deneme")+")"),
			text:   fmt.Sprintf(T("%s şarjı %%%d seviyesine düştü. Lütfen şarja takın."), KindMouse.Label(), 15),
			spoken: fmt.Sprintf(T("%s pili yüzde %d. Lütfen şarja takın."), KindMouse.Label(), 15)})
	case id == idAutostart:
		setAutostart(!autostartEnabled())
	case id == idRefresh:
		select {
		case a.refresh <- struct{}{}:
		default:
		}
	case id == idDiag:
		shellOpen(logPath())
	case id == idReport:
		a.reportDialog()
		return
	case id == idUpdate:
		a.updateDialog()
		return
	case id == idCheckUpdate:
		go a.checkUpdateNow(true)
		return
	case id == idG435:
		a.s.NoG435 = !a.s.NoG435
		g435ACBPaused.Store(a.s.NoG435)
		if !a.s.NoG435 {
			g435Resume()
		}
	case id == idAutoUpdate:
		a.s.NoUpdateCheck = !a.s.NoUpdateCheck
	case id == idWhatsNew:
		a.whatsNewDialog()
		return
	case id == idAllMonitors:
		a.s.OnlyPrimary = !a.s.OnlyPrimary
	case id == idUnsupported:
		a.unsupportedDialog()
		return
	case id >= idLangBase && id <= idLangBase+len(languages):
		if id == idLangBase {
			a.s.Lang = ""
		} else {
			a.s.Lang = languages[id-idLangBase-1].code
		}
		setLang(a.s.Lang)
		a.traySig = ""
		a.updateTray()
	case id == idAbout:
		a.about()
	case id == idExit:
		a.s.save()
		a.removeZHooks()
		a.removeTray()
		pPostQuitMessage.Call(0)
		return
	}
	a.s.save()
	a.syncAnim()
	a.render(true)
}

// ---------------- about ----------------

func (a *App) about() {
	content := T("Kablosuz kulaklık, mouse ve klavye pil göstergesi.") + "\n\n" +
		T("Sahibi") + ": Volkan Sezer\n" +
		"Discord: <a href=\"" + discordURL + "\">discord.gg/kNE7vd8tYJ</a>\n" +
		"Instagram: <a href=\"https://instagram.com/zetxtv\">@zetxtv</a>\n" +
		T("E-posta") + ": <a href=\"mailto:volkan.sezer@outlook.com.tr\">volkan.sezer@outlook.com.tr</a>\n\n" +
		T("Desteklenenler (2.4 GHz alıcı / kablo)") + ": Logitech, Razer, Corsair, SteelSeries, HyperX, Sony INZONE, " +
		"ASUS ROG / TUF, Glorious, WLmouse, Pulsar, ATK / VXE / VGN, Kysona, LAMZU, Attack Shark, AJAZZ, Akko, " +
		"DAREU, MCHOSE, Rampage, MageGee " + T("ve aynı yongaları kullanan diğer markalar; tüm markaların Bluetooth / Bluetooth LE cihazları ve standart HID pil raporu gönderen alıcılar.") + "\n\n" +
		T("ÇALIŞMAYAN CİHAZ BİLDİR") + "\n" +
		T("Mouse, klavye veya kulaklığınız görünmüyorsa ya da yüzdesi yanlışsa bize bildirin, desteğini ekleyelim:") + " " +
		"<a href=\"zetx:report\">" + T("Çalışmayan cihazı bildir") + "</a> (" + T("rapor hazır gelir") + "), " +
		"<a href=\"" + discordURL + "\">" + T("Discord sunucusu") + "</a> " + T("veya") + " " +
		"<a href=\"mailto:volkan.sezer@outlook.com.tr?subject=ZETX%20BATTERY%20-%20%C3%87al%C4%B1%C5%9Fmayan%20cihaz\">" + T("e-posta") + "</a>.\n\n" +
		"<a href=\"zetx:unsupported\">" + T("Desteklenmeyen cihazlar ve nedenleri") + "</a>"
	if pTaskDialogIndirect.Find() == nil {
		title := u16(appName + " — " + T("Hakkında"))
		main := u16(appName + "  v" + appVersion)
		body := u16(content)
		cb := syscall.NewCallback(func(hwnd, msg, wp, lp, ref uintptr) uintptr {
			if msg == 3 && lp != 0 { // TDN_HYPERLINK_CLICKED
				link := windows.UTF16PtrToString((*uint16)(unsafe.Pointer(lp)))
				if link == "zetx:report" || link == "zetx:unsupported" {
					pPostMessageW.Call(hwnd, 0x0400+102, 2, 0) // TDM_CLICK_BUTTON(IDCANCEL): close About, then open the report window
					var w uintptr
					if link == "zetx:unsupported" {
						w = 1
					}
					pPostMessageW.Call(a.hwnd, wmReport, w, 0)
				} else {
					shellOpen(link)
				}
			}
			return 0
		})
		cfg := make([]byte, 160)
		le := binary.LittleEndian
		le.PutUint32(cfg[0:], 160)
		le.PutUint64(cfg[4:], uint64(a.hwnd))
		le.PutUint64(cfg[12:], uint64(a.hinst))
		le.PutUint32(cfg[20:], 0x0001|0x0008) // TDF_ENABLE_HYPERLINKS | TDF_ALLOW_DIALOG_CANCELLATION
		le.PutUint32(cfg[24:], 0x0020)        // close button
		le.PutUint64(cfg[28:], uint64(uintptr(unsafe.Pointer(title))))
		le.PutUint64(cfg[36:], 0xFFFD) // TD_INFORMATION_ICON
		le.PutUint64(cfg[44:], uint64(uintptr(unsafe.Pointer(main))))
		le.PutUint64(cfg[52:], uint64(uintptr(unsafe.Pointer(body))))
		le.PutUint64(cfg[140:], uint64(cb))
		r, _, _ := pTaskDialogIndirect.Call(uintptr(unsafe.Pointer(&cfg[0])), 0, 0, 0)
		runtime.KeepAlive(title)
		runtime.KeepAlive(main)
		runtime.KeepAlive(body)
		if r == 0 {
			return
		}
	}
	plain := regexp.MustCompile(`<a href="[^"]*">|</a>`).ReplaceAllString(content, "")
	msgBox(appName+" v"+appVersion+"\n\n"+plain, appName+" — "+T("Hakkında"), MB_ICONINFORMATION)
}
