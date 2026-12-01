//go:build windows

package main

import (
	"fmt"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

// ---------------- ATK N9 Pro / N9 Ultra headsets ----------------
//
// The 2.4 GHz dongle (373B:11CB N9 Pro, 373B:1204 N9 Ultra) is a sound card with a USB serial
// port next to it, and ATK HUB asks for the battery through that port, not over HID (the HID
// collection FF02 is the firmware update channel: nothing is written to it). 9600 baud 8N1, both
// directions are 64-byte frames: [0] data bytes + 2, [1] category, [2] command, [3..] data.
//
//	02 00 04  is the headset there:  reply 04 00 04 xx 01   (01 = yes)
//	02 00 03  battery:               reply 04 00 03 xx LL   (LL: bit 7 charging, rest = percent)
//
// The port has one user at a time: while ATK HUB is open the headset cannot be asked.
// Protocol facts: ibroxiim/atk-n9-mac, HeyOkay/HaloBattery, qu1ncky/BatteryTray (MIT).

var comPortGUID = mustGUID("{86E0D1E0-8089-11D0-9CE4-08003E301F73}")

func atkHeadsetModel(h hidInfo) (ssModel, bool) {
	if h.VID != vidATK || h.UsagePage < 0xFF00 {
		return ssModel{}, false
	}
	switch h.PID {
	case 0x11CB:
		return ssModel{name: "N9 Pro", brand: "ATK", p: &pATKHeadset}, true
	case 0x1204:
		return ssModel{name: "N9 Ultra", brand: "ATK", p: &pATKHeadset}, true
	}
	return ssModel{}, false
}

var pATKHeadset = ssProto{kind: KindHeadset, iface: -1, noTransport: true,
	query: g435Throttled(atkHeadsetRead, time.Minute, time.Minute, 2*time.Minute, nil)}

// atkReplyValue returns the second data byte of a whole frame answering `command`.
func atkReplyValue(f []byte, command byte) (byte, bool) {
	if len(f) != 64 || f[0] < 4 || f[0] >= 64 || f[1] != 0x00 || f[2] != command {
		return 0, false
	}
	return f[4], true
}

func atkHeadsetRead(c hidInfo) (ssResult, []byte, bool) {
	want := fmt.Sprintf("vid_%04x&pid_%04x", c.VID, c.PID)
	path := ""
	for _, it := range enumInterfaces(comPortGUID) {
		if strings.Contains(strings.ToLower(it.Path), want) {
			path = it.Path
			break
		}
	}
	if path == "" {
		return ssResult{}, nil, false
	}
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return ssResult{}, nil, false
	}
	// no sharing, as a serial port wants it; fails while ATK HUB has the port
	h, err := windows.CreateFile(p, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return ssResult{}, nil, false
	}
	defer windows.CloseHandle(h)
	var dcb windows.DCB
	dcb.DCBlength = uint32(28)
	if windows.GetCommState(h, &dcb) != nil {
		return ssResult{}, nil, false
	}
	dcb.BaudRate = 9600
	dcb.Flags = 1 | 1<<4 | 1<<12 // binary, DTR on, RTS on
	dcb.ByteSize, dcb.Parity, dcb.StopBits = 8, 0, 0
	if windows.SetCommState(h, &dcb) != nil {
		return ssResult{}, nil, false
	}
	if windows.SetCommTimeouts(h, &windows.CommTimeouts{ReadTotalTimeoutConstant: 200, WriteTotalTimeoutConstant: 500}) != nil {
		return ssResult{}, nil, false
	}
	ask := func(command byte) (byte, bool) {
		req := make([]byte, 64)
		req[0], req[2] = 0x02, command
		windows.PurgeComm(h, 0x0008) // what the dongle sent by itself
		var n uint32
		if windows.WriteFile(h, req, &n, nil) != nil || n != 64 {
			return 0, false
		}
		deadline := time.Now().Add(time.Second)
		frame := make([]byte, 64)
		filled := 0
		for time.Now().Before(deadline) {
			if windows.ReadFile(h, frame[filled:], &n, nil) != nil {
				return 0, false
			}
			filled += int(n)
			if filled < 64 {
				continue
			}
			filled = 0
			if v, ok := atkReplyValue(frame, command); ok {
				return v, true
			}
		}
		return 0, false
	}
	link, ok := ask(0x04)
	if !ok {
		return ssResult{}, nil, false
	}
	if link != 0x01 {
		return ssResult{offline: true}, []byte{link}, true
	}
	v, ok := ask(0x03)
	if !ok || v&0x7F > 100 {
		return ssResult{}, nil, false
	}
	return ssResult{pct: int(v & 0x7F), charging: v&0x80 != 0}, []byte{link, v}, true
}

// ---------------- PixArt 8K receiver 093A:522C (Incott and other mice) ----------------
//
// Nothing is sent. The mouse reports by itself while it is being used: input report 09 on the
// vendor collection FF05:0001, "09 BB ..": BB bit 7 = charging, the rest = percent. Other brands
// share the same IDs (e.g. "W1") and some of them send this report only to their own software:
// such a mouse is simply never heard. Protocol facts: OpenMouse mouse-protocol, qu1ncky/BatteryTray.

const vidPixArt = 0x093A

func pixartModel(h hidInfo) (ssModel, bool) {
	if h.VID != vidPixArt || (h.PID != 0x522C && h.PID != 0x622C) || h.UsagePage != 0xFF05 || h.Usage != 1 || h.InLen < 8 {
		return ssModel{}, false
	}
	name := strings.TrimSpace(h.Product)
	if name == "" {
		name = "2.4 GHz mouse"
	}
	return ssModel{name: name, brand: "", p: &pPixart, kind: KindMouse, kindSet: true}, true
}

func pixartParse(r []byte) (ssResult, bool) {
	if len(r) < 3 || r[0] != 0x09 {
		return ssResult{}, false
	}
	pct, chg := int(r[1]&0x7F), r[1]&0x80 != 0
	if pct > 100 || pct == 0 {
		return ssResult{}, false // 0 = the receiver has nothing (mouse off)
	}
	return ssResult{pct: pct, charging: chg}, true
}

var pixartLast = map[string]ssResult{}

var pPixart = ssProto{kind: KindMouse, iface: -1, page: 0xFF05, passive: true,
	query: func(d *ssDev, c hidInfo) (ssResult, []byte, bool) {
		var seen []byte
		for {
			raw, ok := d.t.recv(time.Millisecond, func([]byte) bool { return true })
			if !ok {
				break
			}
			if res, ok := pixartParse(raw); ok {
				pixartLast[d.key] = res
				seen = append([]byte{}, raw[:min(len(raw), 8)]...)
			}
		}
		if res, ok := pixartLast[d.key]; ok {
			return res, seen, true
		}
		return ssResult{}, nil, false
	}}

// ---------------- Xenta 2.4 GHz receivers 1D57:FA60 / FA65 ----------------
//
// Attack Shark (X11, X3, X6, R1, V3, X8 ...), FURYCUBE, Delux, Inphic, MAMBASNAKE and IO mice.
// Nothing is ever sent: about every 2 s the mouse pushes a 5-byte input report on the receiver's
// collection with usage page 000A (one firmware of the 8K receiver: FF00:0001):
//
//	03 MM 40 ST LL    MM model code, 40 (or 41 / 43) = battery frame,
//	                  ST 01 = on battery with LL = percent, 02 / 03 = on external power
//	code 10 (X6 / R1): ST is the DPI stage and LL the level in tens
//
// Every link-up starts with one false "100%" frame, so a level counts once two frames in a row
// agree. Only known model codes are read. Protocol facts: daeoxide/attackshark-battery-windows,
// OpenMouse mouse-protocol, qu1ncky/BatteryTray (MIT).

const vidXenta = 0x1D57

var xentaPIDs = map[uint16]bool{0xFA60: true, 0xFA65: true, 0xFA55: true, 0x2155: true, 0xFA71: true, 0x2126: true, 0x2015: true}

// xentaCodes: model code -> brand; codes seen on real mice and in the brands' common web driver.
var xentaCodes = map[byte]string{
	0x55: "Attack Shark", 0x4E: "Attack Shark", 0xE5: "Attack Shark", 0x10: "Attack Shark", 0x07: "Attack Shark",
	0x08: "Attack Shark", 0x24: "Attack Shark", 0x01: "Attack Shark", 0x4D: "Attack Shark", 0x85: "Attack Shark",
	0xB1: "Attack Shark", 0xBE: "Attack Shark", 0x02: "Attack Shark", 0x06: "Attack Shark", 0xEA: "Attack Shark",
	0x0E: "Attack Shark", 0x20: "Delux", 0x30: "Delux", 0x50: "Delux", 0x3D: "Delux", 0x73: "Inphic", 0x74: "Inphic",
	0x95: "Inphic", 0x41: "Inphic", 0x92: "Inphic", 0x42: "Inphic", 0x90: "Inphic", 0x93: "Inphic", 0x99: "Inphic",
	0x66: "FURYCUBE", 0x05: "FURYCUBE", 0xC2: "FURYCUBE", 0xC3: "FURYCUBE", 0xC9: "FURYCUBE", 0x77: "FURYCUBE",
	0x9F: "FURYCUBE", 0x47: "IO Nova", 0xBC: "MAMBASNAKE",
}

func xentaModel(h hidInfo) (ssModel, bool) {
	if h.VID != vidXenta || !xentaPIDs[h.PID] || h.InLen < 5 {
		return ssModel{}, false
	}
	if h.UsagePage != 0x000A && !(h.PID == 0xFA65 && h.UsagePage == 0xFF00 && h.Usage == 1) {
		return ssModel{}, false
	}
	return ssModel{name: "2.4G kablosuz mouse", brand: "", p: &pXenta, kind: KindMouse, kindSet: true}, true
}

// xentaParse: ok = a battery frame of a known model. pct 0 = no level in this frame.
func xentaParse(r []byte) (code byte, pct int, onPower, ok bool) {
	if len(r) < 5 || r[0] != 0x03 || (r[2] != 0x40 && r[2] != 0x41 && r[2] != 0x43) {
		return
	}
	code = r[1]
	if _, known := xentaCodes[code]; !known {
		return
	}
	st, lv := r[3], int(r[4])
	if code == 0x10 { // level in tens, no charging state
		if lv > 10 {
			return
		}
		return code, lv * 10, false, true
	}
	switch {
	case st == 0x01 && lv <= 100:
		if (code == 0x24 || code == 0x85) && lv <= 10 {
			lv = 0 // may be tens: not proven for these two
		}
		return code, lv, false, true
	case st == 0x02 || st == 0x03:
		return code, 0, true, true
	}
	return
}

type xentaState struct {
	have    bool
	res     ssResult
	prev    [5]byte
	hasPrev bool
	logged  map[byte]bool
}

var xentaStates = map[string]*xentaState{}

var pXenta = ssProto{kind: KindMouse, iface: -1, page: 0x000A, passive: true,
	query: func(d *ssDev, c hidInfo) (ssResult, []byte, bool) {
		st := xentaStates[d.key]
		if st == nil {
			st = &xentaState{logged: map[byte]bool{}}
			xentaStates[d.key] = st
		}
		var seen []byte
		for {
			raw, ok := d.t.recv(time.Millisecond, func([]byte) bool { return true })
			if !ok {
				break
			}
			if len(raw) < 5 || raw[0] != 0x03 {
				continue
			}
			code, pct, onPower, ok := xentaParse(raw)
			if !ok {
				if (raw[2] == 0x40 || raw[2] == 0x41 || raw[2] == 0x43) && !st.logged[raw[1]] {
					st.logged[raw[1]] = true
					logf("    Xenta alici: bilinmeyen model kodu, cerceve % X", raw[:5])
				}
				continue
			}
			var cur [5]byte
			copy(cur[:], raw[:5])
			agree := st.hasPrev && st.prev == cur
			st.prev, st.hasPrev = cur, true
			if !agree {
				continue
			}
			switch {
			case onPower:
				if !st.have {
					st.res = ssResult{pct: -1}
				}
				st.res.charging, st.have = true, true
			case pct > 0:
				st.res, st.have = ssResult{pct: pct}, true
			default:
				continue
			}
			seen = append([]byte{}, raw[:5]...)
			ssSlotMu.Lock()
			ssSlots[d.key] = ssSlot{kind: KindMouse, name: xentaCodes[code] + " mouse"}
			ssSlotMu.Unlock()
		}
		if st.have {
			return st.res, seen, true
		}
		return ssResult{}, nil, false
	}}
