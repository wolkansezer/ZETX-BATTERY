//go:build windows

package main

import (
	"strings"
	"sync"
	"time"
)

// Evision keyboards on the shared 2.4 GHz receiver 320F:5088 (or USB cable 320F:5055): VGN / VXE
// keyboards (VXE V87, S99, V98 PRO, N75 PRO, VXE75), ATK V75X and some "Wireless Gaming Keyboard"s.
// Vendor collection FF1C:0092, report 04 (from ATK HUB / VGN HUB, as documented by HaloBattery and
// BatteryHub):
//
//	request 04 SL SH 1A VV 00 ...     SL SH = sequence (LE), VV = 06 for VGN models, else 00
//	reply   04 SL SH 1A .. 00 00 .. PP ST   PP = level 0..100, ST = 0 on battery, 1/2 charging
//
// The reply can take up to ~1 s. Over the receiver the keyboard is asked at most every 10 minutes
// so it is not kept awake; in between the last value is shown.

var evisionModels = map[string]bool{ // product string -> VGN variant of the request
	"atk v75x 2.4g dongle": false, "atk v75x": false, "vxe v75x 2.4g dongle": false, "vxe v75x": false,
	"vgn s99 2.4g dongle": true, "vgn s99": true,
	"vgn v98pro v2 2.4g dongle": true, "vgn v98pro v2": true, "vgn v98 pro 2.4g dongle": true, "vgn v98pro": true,
	"vgn n75 pro 2.4g dongle": true, "vgn n75 pro": true,
	"vgn vxe75 v2 2.4g dongle": true, "vgn vxe75 v2": true, "vgn vxe75 2.4g dongle": true, "vgn vxe75": true,
	"vxe v87 2.4g dongle": true, "vxe v87": true, "vxe v87 rgb": true,
	"wireless gaming keyboard": false,
}

func evisionModel(h hidInfo) (ssModel, bool) {
	if h.VID != 0x320F || (h.PID != 0x5088 && h.PID != 0x5055) || h.UsagePage != 0xFF1C || h.OutLen < 33 || h.InLen < 11 {
		return ssModel{}, false
	}
	prod := strings.ToLower(strings.TrimSpace(h.Product))
	vgn, ok := evisionModels[prod]
	if !ok {
		return ssModel{}, false // 320F:5088 is shared by keyboards that don't answer this request
	}
	name := strings.TrimSpace(h.Product)
	if i := strings.Index(strings.ToLower(name), " 2.4g dongle"); i > 0 {
		name = name[:i]
	}
	p := &pEvision
	if vgn {
		p = &pEvisionVGN
	}
	return ssModel{name: name, brand: "", p: p, kind: KindKeyboard, kindSet: true}, true
}

type evisionState struct {
	seq      uint16
	have     bool
	last     ssResult
	raw      []byte
	nextAsk  time.Time
	answered bool
}

var (
	evisionMu  sync.Mutex
	evisionSts = map[string]*evisionState{}
)

func evisionQuery(vv byte) func(d *ssDev, c hidInfo) (ssResult, []byte, bool) {
	return func(d *ssDev, c hidInfo) (ssResult, []byte, bool) {
		evisionMu.Lock()
		st := evisionSts[d.key]
		if st == nil {
			st = &evisionState{seq: 1}
			evisionSts[d.key] = st
		}
		evisionMu.Unlock()
		cable := c.PID == 0x5055
		if !cable && st.have && time.Now().Before(st.nextAsk) {
			return st.last, st.raw, true
		}
		st.seq++
		if st.seq == 0 {
			st.seq = 1
		}
		lo, hi := byte(st.seq), byte(st.seq>>8)
		req := []byte{0x04, lo, hi, 0x1A, vv}
		data, ok := d.xfer(c, req, func(r []byte) bool {
			return len(r) >= 10 && r[0] == 0x04 && r[1] == lo && r[2] == hi && r[3] == 0x1A &&
				r[5] == 0 && r[6] == 0 && !(r[8] == 0 && r[9] == 0) // not the request echoed back
		}, 2500*time.Millisecond)
		if !ok || data[8] > 100 || data[9] > 2 {
			if st.have {
				st.nextAsk = time.Now().Add(2 * time.Minute)
				return st.last, st.raw, true // keyboard asleep: keep the last value for a while
			}
			return ssResult{}, nil, false
		}
		st.last = ssResult{pct: int(data[8]), charging: data[9] != 0 && data[8] < 100}
		st.raw = append([]byte{}, data[:10]...)
		st.have, st.answered = true, true
		st.nextAsk = time.Now().Add(10 * time.Minute)
		return st.last, st.raw, true
	}
}

var (
	pEvision    = ssProto{kind: KindKeyboard, query: evisionQuery(0x00)}
	pEvisionVGN = ssProto{kind: KindKeyboard, query: evisionQuery(0x06)}
)
