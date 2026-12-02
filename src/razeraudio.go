//go:build windows

package main

import (
	"sync/atomic"
	"time"
)

// ---------------- Razer headsets, "report 02" ----------------
//
// BlackShark V3, BlackShark V2 HyperSpeed, Kraken V4, Kraken V4 Pro, Kraken Kitty V3 Pro. None speaks the 90-byte
// report of Razer's mice. A 64-byte output report on the vendor collection FF14:0001 (FF00:0001 on the V4 Pro hub),
// answered by input report 02:
//
//	request 02 00 SS 00 00 00 04 00 00 RR CC ..              [62] XOR of bytes 0..61
//	reply   02 TT SS 00 00 00 LL 00 xx RR CC 01 NN VV ..     [62] XOR of bytes 1..61 (BlackShark V3: 0..61)
//
// SS = 60 (V2 HyperSpeed counts in the low 5 bits), RR 80 = the headset behind the receiver, 00 = the receiver
// itself or a headset on its cable, CC 21 battery % / 2A charging, TT 02 = done (01 / 03 busy), FF = not ready.
// Read commands only. The BlackShark V3 drops its 2.4 GHz link when asked every few seconds, so it is asked every
// 5 minutes (after the two wake frames Synapse sends first); the others every minute.
// Protocol facts: qu1ncky/BatteryTray (MIT, razer_audio.rs), OpenRazer PRs #2974 / #2794, HaloBattery.

const (
	ra02Headset  = 0x80
	ra02Direct   = 0x00
	ra02Firmware = 0x02
	ra02Battery  = 0x21
	ra02Charging = 0x2A
	ra02NotReady = 0xFF
)

type ra02Model struct {
	name     string
	cable    bool // the headset on its own cable: no route
	counting bool // sequence number in byte 2 (V2 HyperSpeed)
	v3       bool
}

var ra02Models = map[uint16]ra02Model{
	0x057A: {name: "BlackShark V3", v3: true},
	0x0565: {name: "BlackShark V2 HyperSpeed", counting: true},
	0x056E: {name: "BlackShark V2 HyperSpeed", counting: true, cable: true},
	0x056C: {name: "Kraken V4"},
	0x0568: {name: "Kraken V4 Pro"},
	0x0567: {name: "Kraken V4 Pro", cable: true},
	0x0588: {name: "Kraken Kitty V3 Pro"},
	0x0587: {name: "Kraken Kitty V3 Pro", cable: true},
}

func razerAudioModel(h hidInfo) (ssModel, bool) {
	m, ok := ra02Models[h.PID]
	if !ok || (h.UsagePage != 0xFF14 && h.UsagePage != 0xFF00) || h.Usage != 1 || h.InLen < 64 || h.OutLen < 64 {
		return ssModel{}, false
	}
	p := &pRazer02
	if m.v3 {
		p = &pRazer02V3
	}
	return ssModel{name: m.name, brand: "Razer", p: p}, true
}

func ra02Xor(b []byte) byte {
	var x byte
	for _, v := range b {
		x ^= v
	}
	return x
}

var ra02Seq atomic.Uint32

func ra02Frame(route, command, seq byte) []byte {
	f := make([]byte, 64)
	f[0], f[2], f[6], f[9], f[10] = 0x02, 0x60|seq&0x1F, 0x04, route, command
	f[62] = ra02Xor(f[:62])
	return f
}

// ra02IsAnswer: whether d answers req (sequence, route, command echoed, "answer" flag, checksum).
func ra02IsAnswer(d, req []byte) bool {
	if len(d) < 64 || d[0] != 0x02 || d[2] != req[2] || d[10] != req[10] || d[11] != 0x01 {
		return false
	}
	if d[9] != req[9] && !(req[9] == ra02Direct && d[9] == ra02Headset) {
		return false
	}
	sum := ra02Xor(d[1:62])
	return d[62] == sum || d[62] == sum^d[0]
}

// ra02Value: the first value byte of a "done" answer; busy=true for 01 / 03.
func ra02Value(d []byte) (v byte, busy, ok bool) {
	switch d[1] {
	case 0x01, 0x03:
		return 0, true, false
	case 0x02:
		if d[12] >= 1 && int(d[6])-4 == int(d[12]) {
			return d[13], false, true
		}
	}
	return 0, false, false
}

func ra02Read(c hidInfo) (ssResult, []byte, bool) {
	m := ra02Models[c.PID]
	t, err := newTransport("", 0, 0, c.Path, c.InLen, c.OutLen)
	if err != nil {
		return ssResult{}, nil, false
	}
	defer t.Close()
	out := func(f []byte) []byte {
		o := make([]byte, c.OutLen)
		copy(o, f)
		return o
	}
	get := func(route, command byte, timeout time.Duration) (byte, bool) {
		for try := 0; try < 2; try++ {
			var seq byte
			if m.counting {
				seq = byte(ra02Seq.Add(1))
			}
			req := ra02Frame(route, command, seq)
			t.drain()
			if t.write(t.long, out(req)) != nil {
				return 0, false
			}
			r, ok := t.recv(timeout, func(d []byte) bool {
				if len(d) > 0 && d[0] == 0 && len(d) == 65 {
					d = d[1:]
				}
				return ra02IsAnswer(d, req)
			})
			if !ok {
				return 0, false
			}
			if len(r) == 65 && r[0] == 0 {
				r = r[1:]
			}
			v, busy, ok := ra02Value(r)
			if busy {
				time.Sleep(50 * time.Millisecond)
				continue
			}
			return v, ok
		}
		return 0, false
	}
	route := byte(ra02Headset)
	if m.cable {
		route = ra02Direct
	}
	var level, chg byte
	var okL, okC bool
	if m.v3 {
		// Synapse's wake frames to the receiver itself; without them it does not pass the others on
		for _, cmd := range []byte{ra02Firmware, ra02Charging} {
			if t.write(t.long, out(ra02Frame(ra02Direct, cmd, 0))) != nil {
				return ssResult{}, nil, false
			}
			time.Sleep(3 * time.Millisecond)
		}
		chg, okC = get(ra02Headset, ra02Charging, 300*time.Millisecond)
		level, okL = get(ra02Headset, ra02Battery, 600*time.Millisecond)
		if okL && level == ra02NotReady {
			time.Sleep(700 * time.Millisecond)
			level, okL = get(ra02Headset, ra02Battery, 600*time.Millisecond)
		}
	} else {
		level, okL = get(route, ra02Battery, 800*time.Millisecond)
		if okL && level <= 100 {
			chg, okC = get(route, ra02Charging, 800*time.Millisecond)
		}
	}
	if !okL {
		return ssResult{offline: true}, nil, true // receiver is there, headset silent or off
	}
	if level > 100 {
		return ssResult{offline: true}, []byte{level}, true
	}
	res := ssResult{pct: int(level)}
	if okC {
		res.charging = chg != 0 && chg != ra02NotReady
	} else if m.cable && c.PID == 0x0567 {
		res.charging = level < 100 // Kraken V4 Pro on its cable gives no charging state while it charges
	}
	return res, []byte{level, chg}, true
}

var (
	pRazer02   = ssProto{kind: KindHeadset, iface: -1, noTransport: true, query: g435Throttled(ra02Read, time.Minute, time.Minute, time.Minute, nil)}
	pRazer02V3 = ssProto{kind: KindHeadset, iface: -1, noTransport: true, query: g435Throttled(ra02Read, 5*time.Minute, time.Minute, time.Minute, nil)}
)
