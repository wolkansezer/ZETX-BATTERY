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
