//go:build windows

package main

import (
	"fmt"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ---------------- Areson receivers with the level in 10 % steps ----------------
//
// The Redragon / Areson "2.4G Wireless Receiver" family answers GetPower (see pCompxFeat) with
// the level as 0..10 (x 10 %): FA07, FA08, FA4A, FA59, FA3F, and the Rampage FURYZ's receiver FA3F
// and cable FA40 (a full mouse read 10). Source: BatteryHub areson.rs / redragon-m913-battery-tray.
var aresonTenths = map[uint16]bool{0xFA07: true, 0xFA08: true, 0xFA4A: true, 0xFA59: true, 0xFA3F: true, 0xFA40: true}

// The receiver and the mouse's own cable (FA40) are both seen while the cable is plugged in;
// both get the same name, so the list shows the mouse once.
var aresonNames = map[uint16]string{0xFA3F: "FURYZ", 0xFA40: "FURYZ"}

// ---------------- ATK / VXE mice on the "NK mouse NANO dongle" 373B:1216 ----------------
//
// ATK A9 PLUS (Dragonfly), VXE R1 NK and others on this dongle. Vendor collection FF05:0001,
// 64-byte report 08 (ATK's "BITMOUSE" protocol, documented by HaloBattery, mouse-battery and
// BatteryHub atk.rs):
//
//	request 08 SS 72 02 00 01 CC 01 00..   SS = sum of bytes 2..63, CC 07 = level, 0F = charging
//	reply   08 72 ST QQ 00 CC 01 VV        ST FF = error, VV = value
//
// No reply: the mouse sleeps; it is asked again after a minute, showing the last level meanwhile.
var atkNKIDs = map[uint16]bool{0x1216: true, 0x1263: true, 0x1264: true, 0x12DC: true, 0x133F: true}

func atkNKModel(h hidInfo) (ssModel, bool) {
	if h.VID != vidATK || !atkNKIDs[h.PID] || h.UsagePage != 0xFF05 || h.Usage != 1 || h.OutLen < 64 || h.InLen < 8 {
		return ssModel{}, false
	}
	return ssModel{name: "ATK / VXE mouse", brand: "", p: &pATKNK, kind: KindMouse, kindSet: true}, true
}

type lastValue struct {
	have    bool
	res     ssResult
	raw     []byte
	nextAsk time.Time
}

var (
	lastMu  sync.Mutex
	lastMap = map[string]*lastValue{}
)

func lastFor(key string) *lastValue {
	lastMu.Lock()
	defer lastMu.Unlock()
	v := lastMap[key]
	if v == nil {
		v = &lastValue{}
		lastMap[key] = v
	}
	return v
}

func atkNKFrame(cmd byte) []byte {
	r := make([]byte, 64)
	r[0], r[2], r[3], r[5], r[6], r[7] = 0x08, 0x72, 0x02, 0x01, cmd, 0x01
	var sum byte
	for _, b := range r[2:] {
		sum += b
	}
	r[1] = sum
	return r
}

var pATKNK = ssProto{kind: KindMouse,
	query: func(d *ssDev, c hidInfo) (ssResult, []byte, bool) {
		st := lastFor(d.key)
		if st.have && time.Now().Before(st.nextAsk) {
			return st.res, st.raw, true
		}
		ask := func(cmd byte) (byte, bool) {
			data, ok := d.xfer(c, atkNKFrame(cmd), func(r []byte) bool {
				return len(r) >= 8 && r[0] == 0x08 && r[1] == 0x72 && r[5] == cmd
			}, 700*time.Millisecond)
			if !ok || data[2] == 0xFF {
				return 0, false
			}
			return data[7], true
		}
		lv, ok := ask(0x07)
		if !ok || lv < 1 || lv > 100 {
			if st.have {
				st.nextAsk = time.Now().Add(time.Minute)
				return st.res, st.raw, true
			}
			return ssResult{}, nil, false
		}
		ch, _ := ask(0x0F)
		st.res = ssResult{pct: int(lv), charging: ch == 1 && lv < 100}
		st.raw = []byte{lv, ch}
		st.have = true
		st.nextAsk = time.Now().Add(30 * time.Second)
		return st.res, st.raw, true
	}}

// ---------------- Razer Kraken V3 Pro (HyperSpeed dongle 1532:052C) ----------------
//
// Its settings channel is the dongle's USB serial port (COMn), not HID. 9600 8N1, HCI-style frames
// (razer-peripherals-protocol, OmaKraken, BatteryHub kraken_v3pro.rs):
//
//	request 01 F3 FF 18 02 20 24 00 ...                (28 bytes)
//	reply   04 0E 1C 01 F3 FF 00 02 20 24 V0 V1 V2 V3  V0 bit 2 = charging, V3 = level %
//
// A headset that is off doesn't answer. The port has one owner: nothing is opened while Razer
// Synapse runs.
func krakenV3ProModel(h hidInfo) (ssModel, bool) {
	if h.VID != vidRazer || h.PID != 0x052C {
		return ssModel{}, false
	}
	return ssModel{name: "Kraken V3 Pro", brand: "Razer", p: &pKrakenV3Pro, kind: KindHeadset, kindSet: true}, true
}

var pKrakenV3Pro = ssProto{kind: KindHeadset, iface: -1, noTransport: true,
	query: g435Throttled(krakenV3ProRead, time.Minute, time.Minute, 2*time.Minute, nil)}

func processRunning(prefix string) bool {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return true // can't tell: stay away from the port
	}
	defer windows.CloseHandle(snap)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if strings.HasPrefix(strings.ToLower(windows.UTF16ToString(e.ExeFile[:])), prefix) {
			return true
		}
	}
	return false
}

func krakenV3ProRead(c hidInfo) (ssResult, []byte, bool) {
	if processRunning("razer synapse") {
		return ssResult{}, nil, false
	}
	want := fmt.Sprintf("vid_%04x&pid_%04x", c.VID, c.PID)
	for _, it := range enumInterfaces(comPortGUID) {
		if !strings.Contains(strings.ToLower(it.Path), want) {
			continue
		}
		p, err := windows.UTF16PtrFromString(it.Path)
		if err != nil {
			continue
		}
		h, err := windows.CreateFile(p, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
		if err != nil {
			continue
		}
		res, raw, ok := krakenV3ProAsk(h)
		windows.CloseHandle(h)
		if ok {
			return res, raw, true
		}
	}
	return ssResult{}, nil, false
}

func krakenV3ProAsk(h windows.Handle) (ssResult, []byte, bool) {
	var dcb windows.DCB
	dcb.DCBlength = 28
	if windows.GetCommState(h, &dcb) != nil {
		return ssResult{}, nil, false
	}
	dcb.BaudRate = 9600
	dcb.Flags = 1 | 1<<4 | 1<<12
	dcb.ByteSize, dcb.Parity, dcb.StopBits = 8, 0, 0
	if windows.SetCommState(h, &dcb) != nil {
		return ssResult{}, nil, false
	}
	if windows.SetCommTimeouts(h, &windows.CommTimeouts{ReadIntervalTimeout: 50, ReadTotalTimeoutConstant: 150, WriteTotalTimeoutConstant: 500}) != nil {
		return ssResult{}, nil, false
	}
	windows.PurgeComm(h, 0x0008)
	req := make([]byte, 28)
	copy(req, []byte{0x01, 0xF3, 0xFF, 0x18, 0x02, 0x20, 0x24})
	var n uint32
	if windows.WriteFile(h, req, &n, nil) != nil || n != 28 {
		return ssResult{}, nil, false
	}
	var buf []byte
	chunk := make([]byte, 64)
	deadline := time.Now().Add(700 * time.Millisecond)
	for time.Now().Before(deadline) {
		if windows.ReadFile(h, chunk, &n, nil) != nil {
			break
		}
		buf = append(buf, chunk[:n]...)
		if lv, ch, raw, ok := krakenFindStatus(buf); ok {
			return ssResult{pct: lv, charging: ch && lv < 100}, raw, true
		}
	}
	return ssResult{}, nil, false
}

func krakenFindStatus(buf []byte) (int, bool, []byte, bool) {
	for i := 0; i < len(buf); {
		if buf[i] != 0x04 || i+2 >= len(buf) {
			i++
			continue
		}
		end := i + 3 + int(buf[i+2])
		if end > len(buf) {
			return 0, false, nil, false
		}
		p := buf[i:end]
		if len(p) >= 14 && p[1] == 0x0E && p[2] == 0x1C && p[3] == 0x01 && p[4] == 0xF3 && p[5] == 0xFF &&
			p[7] == 0x02 && p[8] == 0x20 && p[9] == 0x24 && p[13] <= 100 {
			return int(p[13]), p[10]&0x04 != 0, append([]byte{}, p[:14]...), true
		}
		i = end
	}
	return 0, false, nil, false
}

// ---------------- SteelSeries Arctis Pro Wireless (base station 1038:1290) ----------------
//
// Interface 0, unnumbered reports: "41 AA" answers [0] = 02 when the headset is off, "40 AA"
// answers [0] = level 0..4 (HeadsetControl, BatteryHub steelseries.rs).
var pArctisProWireless = ssProto{kind: KindHeadset, iface: 0, page: 0xFF00, cmd: []byte{0x00, 0x41, 0xAA},
	query: func(d *ssDev, c hidInfo) (ssResult, []byte, bool) {
		any := func(r []byte) bool { return len(r) > 0 }
		d.t.drain()
		st, ok := d.xfer(c, []byte{0x00, 0x41, 0xAA}, any, time.Second)
		if !ok {
			return ssResult{}, nil, false
		}
		if st[0] == 0x02 {
			return ssResult{offline: true}, st[:1], true
		}
		d.t.drain()
		lv, ok := d.xfer(c, []byte{0x00, 0x40, 0xAA}, func(r []byte) bool { return len(r) > 0 && r[0] <= 4 }, time.Second)
		if !ok {
			return ssResult{}, nil, false
		}
		return ssResult{pct: int(lv[0]) * 25}, []byte{st[0], lv[0]}, true
	}}
