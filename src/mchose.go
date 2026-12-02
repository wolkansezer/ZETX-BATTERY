//go:build windows

package main

import "time"

// ---------------- C-Media headset dongles: MCHOSE V9 Pro, MCHOSE X9, FIFINE HT6 ----------------
//
// One status request, the one the vendor's M HUB sends, on the dongle's vendor collection FF90:
//
//	output report 55 65 01 (report ID 55, padded to 64)  ->  input 55 65 <level> <status>
//	status: 02 on battery, 03 charging, 04 full, 1A headset away / asleep; the V9 Pro also says 00 on the cable.
//
// Other 55 xx reports arrive on the same collection and are waited through. Asked every minute.
// Protocol facts: qu1ncky/BatteryTray (MIT, headset.rs), HeyOkay/HaloBattery.

type c5565 struct {
	name, brand string
	cable00     bool // status 00 = charging on the cable (V9 Pro)
}

var c5565Models = map[uint32]c5565{
	0x291D385D: {"V9 Pro", "MCHOSE", true},
	0x38376045: {"X9", "MCHOSE", false},
	0x314200C3: {"HT6", "FIFINE", false},
}

func c5565Model(h hidInfo) (ssModel, bool) {
	m, ok := c5565Models[uint32(h.VID)<<16|uint32(h.PID)]
	if !ok || h.UsagePage != 0xFF90 || h.OutLen < 4 || h.InLen < 4 {
		return ssModel{}, false
	}
	p := &pC5565
	if m.cable00 {
		p = &pC5565V9
	}
	return ssModel{name: m.name, brand: m.brand, p: p}, true
}

// c5565Status: (known, charging, full) for a status byte.
func c5565Status(s byte, cable00 bool) (bool, bool, bool) {
	switch s {
	case 0x02:
		return true, false, false
	case 0x03:
		return true, true, false
	case 0x04:
		return true, false, true
	case 0x00:
		return cable00, true, false
	}
	return false, false, false
}

// c5565Parse reads a reply; ok=false means "not an answer to the request, keep waiting".
func c5565Parse(r []byte, cable00 bool) (res ssResult, ok bool) {
	if len(r) < 4 || r[0] != 0x55 || r[1] != 0x65 {
		return ssResult{}, false
	}
	if r[3] == 0x1A {
		return ssResult{offline: true}, true
	}
	known, charging, full := c5565Status(r[3], cable00)
	if !known {
		return ssResult{}, false
	}
	if r[2] > 100 || r[2]|r[3] == 0 {
		return ssResult{offline: true}, true // empty reply
	}
	pct := int(r[2])
	if full {
		pct = 100
	}
	return ssResult{pct: pct, charging: charging}, true
}

func c5565Query(cable00 bool) func(d *ssDev, c hidInfo) (ssResult, []byte, bool) {
	return func(d *ssDev, c hidInfo) (ssResult, []byte, bool) {
		var res ssResult
		r, ok := d.xfer(c, []byte{0x55, 0x65, 0x01}, func(r []byte) bool {
			v, ok := c5565Parse(r, cable00)
			res = v
			return ok
		}, time.Second)
		if !ok {
			return ssResult{}, nil, false
		}
		return res, r[:4], true
	}
}

var (
	pC5565   = ssProto{kind: KindHeadset, iface: -1, page: 0xFF90, query: c5565Query(false)}
	pC5565V9 = ssProto{kind: KindHeadset, iface: -1, page: 0xFF90, query: c5565Query(true)}
)

func c5565Known(vid, pid uint16) bool {
	_, ok := c5565Models[uint32(vid)<<16|uint32(pid)]
	return ok
}
