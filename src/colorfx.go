//go:build windows

package main

import (
	"image/color"
	"math"
	"strconv"
	"time"
)

// Colors and animations for the battery icons drawn on the taskbar / desktop:
// a fixed color, a color by battery level, an RGB color cycle, and "breathing" / blinking effects.

type namedColor struct {
	name string // Turkish, translated with T()
	hex  string
}

var iconColors = []namedColor{
	{"Turuncu", "F59A3B"},
	{"Kırmızı", "FF5A5A"},
	{"Yeşil", "6CCB5F"},
	{"Mavi", "4DA3FF"},
	{"Mor", "A77BFF"},
	{"Pembe", "FF6FB5"},
	{"Sarı", "FFD23F"},
	{"Camgöbeği", "3FE0D0"},
}

const (
	timerAnim   = 7
	animFrameMs = 50 // 20 frames per second while an animation is on
)

func parseHex(h string) (color.NRGBA, bool) {
	if len(h) != 6 {
		return color.NRGBA{}, false
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return color.NRGBA{}, false
	}
	return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}, true
}

func hsv(h, s, v float64) color.NRGBA {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return color.NRGBA{uint8((r + m) * 255), uint8((g + m) * 255), uint8((b + m) * 255), 255}
}

// darken keeps bright colors readable on a light taskbar.
func darken(c color.NRGBA, f float64) color.NRGBA {
	return color.NRGBA{uint8(float64(c.R) * f), uint8(float64(c.G) * f), uint8(float64(c.B) * f), c.A}
}

// iconColor is the color of one device's icon and percentage (before the low-battery red and effects).
func iconColor(o renderOpts, d Device, idx int, fg color.NRGBA) color.NRGBA {
	var c color.NRGBA
	switch o.ColorMode {
	case "level":
		switch {
		case d.Percent < 0:
			return fg
		case d.Percent <= 20:
			c = color.NRGBA{255, 90, 90, 255}
		case d.Percent <= 50:
			c = color.NRGBA{255, 200, 60, 255}
		default:
			c = color.NRGBA{108, 203, 95, 255}
		}
	case "custom":
		var ok bool
		if c, ok = parseHex(o.Color); !ok {
			return fg
		}
	case "rgb":
		// a rainbow that moves along the devices: one full turn every 6 s
		c = hsv(o.Phase*60+float64(idx)*55, 0.8, 1)
	default:
		return fg
	}
	if o.Light {
		c = darken(c, 0.72)
	}
	return c
}

// effectAlpha is the brightness multiplier of the breathing / blinking effect at this moment.
func effectAlpha(o renderOpts, low bool) float64 {
	if o.Effect == "" || (o.EffectLow && !low) {
		return 1
	}
	switch o.Effect {
	case "breath": // slow fade in and out, 2.4 s per breath
		return 0.25 + 0.75*(0.5+0.5*math.Sin(2*math.Pi*o.Phase/2.4))
	case "blink": // on 0.6 s, off 0.4 s
		if math.Mod(o.Phase, 1.0) < 0.6 {
			return 1
		}
		return 0.12
	}
	return 1
}

func withAlpha(c color.NRGBA, f float64) color.NRGBA {
	c.A = uint8(float64(c.A) * f)
	return c
}

// animating says whether the bar has to be redrawn many times a second.
func (s *Settings) animating() bool {
	return s.ColorMode == "rgb" || s.Effect != ""
}

var animStart = time.Now()

// syncAnim starts or stops the animation timer to match the settings.
func (a *App) syncAnim() {
	if a.s.animating() && a.s.Mode != "tray" {
		pSetTimer.Call(a.hwnd, timerAnim, animFrameMs, 0)
	} else {
		pKillTimer.Call(a.hwnd, timerAnim)
	}
}
