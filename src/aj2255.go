//go:build windows

package main

import (
	"strings"
	"sync"
	"time"
)

// ---------------- Mice on the "2255" receiver (A8A5:2255, cable A8A4:2255) and the MCHOSE G3 V2 ----------------
//
// AJAZZ AJ139 V2 MC, Smailwolf RS6, K-Snake X11, Noir M2-NEX, MCHOSE G7 Pro and others; MCHOSE G3 V2 (3837:4245,
// cable 3837:418C). Vendor collection FF01:0010, 64-byte reports without a report ID:
//
//	request  55 30 A5 CC 2E 00 ..   CC = low byte of the sum of the bytes after it  (form 0)
//	         55 30 A5 0B 2E 01 01   the vendor's web panel  (form 1); G3 V2 adds one more 01 (form 2)
//	reply    AA 30 .. [8] level %, [9] not 0 on USB power
//
// A receiver whose mouse is off answers level 0. The mouse's own AA FA / AA ED reports are skipped. The form that
// answered is tried first the next time. Read only. Protocol facts: qu1ncky/BatteryTray (MIT, ajazz_mouse.rs),
// ajazz-aj139-macos (MIT), OpenMouse.

type aj2255Family struct {
	name  string
	forms []int
}

var aj2255Families = map[uint32]aj2255Family{
	0xA8A52255: {"", []int{0, 1}},
	0xA8A42255: {"", []int{0, 1}},
	0x38374245: {"MCHOSE G3 V2", []int{2, 1}},
	0x3837418C: {"MCHOSE G3 V2", []int{2, 1}},
}

func aj2255Known(vid, pid uint16) bool {
	_, ok := aj2255Families[uint32(vid)<<16|uint32(pid)]
	return ok
}

func aj2255Model(h hidInfo) (ssModel, bool) {
	f, ok := aj2255Families[uint32(h.VID)<<16|uint32(h.PID)]
	if !ok || h.UsagePage != 0xFF01 || h.InLen < 64 || h.OutLen < 64 {
		return ssModel{}, false
	}
	name := f.name
	if name == "" {
		name = strings.TrimSpace(h.Product)
		if l := strings.ToLower(name); name == "" || strings.Contains(l, "receiver") || strings.Contains(l, "usb") {
			name = "2.4G kablosuz mouse"
		}
	}
	return ssModel{name: name, brand: "", p: &pAJ2255, kind: KindMouse, kindSet: true}, true
}

// aj2255Request: the request body without the report ID.
func aj2255Request(form int) []byte {
	r := make([]byte, 64)
	r[0], r[1], r[2], r[4] = 0x55, 0x30, 0xA5, 0x2E
	if form == 0 {
		var s byte
		for _, b := range r[4:] {
			s += b
		}
		r[3] = s
	} else {
		r[3], r[5], r[6] = 0x0B, 0x01, 0x01
		if form == 2 {
			r[7] = 0x01
		}
	}
	return r
}

// aj2255Parse reads a battery reply (report ID already stripped). ok=false: not the reply.
func aj2255Parse(r []byte) (res ssResult, ok bool) {
	if len(r) < 10 || r[0] != 0xAA || r[1] != 0x30 {
		return ssResult{}, false
	}
	level, charging := int(r[8]), r[9] != 0
	if level > 100 || (level == 0 && !charging) {
		return ssResult{offline: true}, true // receiver answering for a mouse it cannot reach
	}
	return ssResult{pct: level, charging: charging}, true
}

var (
	aj2255Mu   sync.Mutex
	aj2255Form = map[string]int{}
)

var pAJ2255 = ssProto{kind: KindMouse, iface: -1, page: 0xFF01,
	query: func(d *ssDev, c hidInfo) (ssResult, []byte, bool) {
		f := aj2255Families[uint32(c.VID)<<16|uint32(c.PID)]
		forms := append([]int(nil), f.forms...)
		aj2255Mu.Lock()
		if last, ok := aj2255Form[d.key]; ok {
			for i, v := range forms {
				if v == last {
					forms[0], forms[i] = forms[i], forms[0]
				}
			}
		}
		aj2255Mu.Unlock()
		for _, form := range forms {
			var res ssResult
			r, ok := d.xfer(c, append([]byte{0x00}, aj2255Request(form)...), func(r []byte) bool {
				v, ok := aj2255Parse(r)
				res = v
				return ok
			}, 700*time.Millisecond)
			if ok {
				aj2255Mu.Lock()
				aj2255Form[d.key] = form
				aj2255Mu.Unlock()
				return res, r[:10], true
			}
		}
		return ssResult{}, nil, false
	}}
