//go:build windows

package main

import (
	"fmt"
	"math"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Battery icons on the taskbars of the other monitors ("Show my taskbar on all displays"):
// one extra layered window per Shell_SecondaryTrayWnd, drawn left of that taskbar's clock.

// secondaryTaskbars lists the taskbars Windows shows on the other monitors.
func secondaryTaskbars() []uintptr {
	var out []uintptr
	var prev uintptr
	cls := u16("Shell_SecondaryTrayWnd")
	for i := 0; i < 16; i++ {
		h, _, _ := pFindWindowExW.Call(0, prev, uintptr(unsafe.Pointer(cls)), 0)
		if h == 0 {
			break
		}
		if v, _, _ := pIsWindowVisible.Call(h); v != 0 {
			out = append(out, h)
		}
		prev = h
	}
	return out
}

// taskbarScale is the drawing scale for a horizontal taskbar of the given height.
func (a *App) taskbarScale(height int) float64 {
	scale := float64(height) / 40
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
	if maxS := float64(height) / limit; scale > maxS {
		scale = maxS
	}
	return scale
}

// secondaryClockLeft is where the clock of a secondary taskbar starts.
func secondaryClockLeft(tb uintptr, r RECT) int32 {
	if c, _, _ := pFindWindowExW.Call(tb, 0, uintptr(unsafe.Pointer(u16("ClockButton"))), 0); c != 0 {
		if v, _, _ := pIsWindowVisible.Call(c); v != 0 {
			return getRect(c).Left // Windows 10
		}
	}
	if windows.RtlGetVersion().BuildNumber >= 22000 {
		// Windows 11 draws the clock (and on newer builds the ^ arrow and tray icons too) without
		// windows of their own. The main taskbar's notification area holds the same things, so leave
		// as much room as it takes there, scaled to this taskbar's height; at least the clock's room.
		room := int32(float64(r.Bottom-r.Top) * 2.4)
		if ptb, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(u16("Shell_TrayWnd"))), 0); ptb != 0 {
			pr := getRect(ptb)
			if tray, _, _ := pFindWindowExW.Call(ptb, 0, uintptr(unsafe.Pointer(u16("TrayNotifyWnd"))), 0); tray != 0 && pr.Bottom > pr.Top {
				w := float64(pr.Right-getRect(tray).Left) * float64(r.Bottom-r.Top) / float64(pr.Bottom-pr.Top)
				if int32(w) > room {
					room = int32(w)
				}
			}
		}
		return r.Right - room
	}
	return r.Right - 4
}

func (a *App) newExtraWindow() uintptr {
	ex := uintptr(WS_EX_LAYERED | WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE)
	h, _, _ := pCreateWindowExW.Call(ex, uintptr(unsafe.Pointer(u16("ZETXBatteryBar"))), uintptr(unsafe.Pointer(u16(appName))),
		WS_POPUP, 0, 0, 10, 10, 0, 0, a.hinst, 0)
	return h
}

func (a *App) hideExtras() {
	for _, h := range a.extra {
		pShowWindow.Call(h, SW_HIDE)
	}
	a.extraSig = ""
}

// renderExtras draws the bar on every secondary taskbar (taskbar mode only).
func (a *App) renderExtras(force bool, opts renderOpts) {
	if a.s.Mode != "taskbar" || a.s.OnlyPrimary {
		a.hideExtras()
		return
	}
	tbs := secondaryTaskbars()
	type place struct {
		r     RECT
		clock int32
	}
	var places []place
	for _, tb := range tbs {
		r := getRect(tb)
		if r.Right-r.Left <= r.Bottom-r.Top { // vertical taskbar: no room for the bar
			continue
		}
		if a.fsMon != 0 {
			if mon, _, _ := pMonitorFromWindow.Call(tb, MONITOR_DEFAULTTONEAREST); mon == a.fsMon {
				continue // a full-screen game or video on this monitor
			}
		}
		places = append(places, place{r, secondaryClockLeft(tb, r)})
	}
	sig := fmt.Sprintf("%v|%v|%v|%d", opts, a.shown, places, time.Now().Minute())
	if !force && sig == a.extraSig {
		return
	}
	a.extraSig = sig
	for len(a.extra) < len(places) {
		h := a.newExtraWindow()
		if h == 0 {
			break
		}
		a.extra = append(a.extra, h)
	}
	for i, h := range a.extra {
		if i >= len(places) {
			pShowWindow.Call(h, SW_HIDE)
			continue
		}
		p := places[i]
		o := opts
		o.Height = int(p.r.Bottom - p.r.Top)
		o.Scale = a.taskbarScale(o.Height)
		img := renderBar(a.fs, a.shown, o)
		for j := 3; j < len(img.Pix); j += 4 {
			if img.Pix[j] == 0 {
				img.Pix[j] = 1 // answer the right click (see render)
			}
		}
		w := int32(img.Rect.Dx())
		x := p.clock - w - int32(2*o.Scale)
		a.presentOn(h, img, x, p.r.Top, 255)
		pShowWindow.Call(h, SW_SHOWNOACTIVATE)
		pSetWindowPos.Call(h, HWND_TOPMOST, 0, 0, 0, 0, SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE)
	}
}

// extraOpts are the drawing options of the secondary bars when the main bar is hidden.
func (a *App) extraOpts() renderOpts {
	o := renderOpts{
		Light: a.light, Clock: a.s.ShowClock, Threshold: a.s.Threshold,
		ColorMode: a.s.ColorMode, Color: a.s.Color, Effect: a.s.Effect, EffectLow: a.s.EffectLow,
	}
	if a.s.animating() {
		o.Phase = math.Round(time.Since(animStart).Seconds()*20) / 20
	}
	return o
}
