//go:build windows

package main

import (
	"sort"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Razer Barracuda X (2022) on its 2.4 GHz dongle. Like the Logitech G435 the dongle only bridges
// Airoha "PA" commands to the headset and the battery comes back as a voltage:
//
//	PA command: 50 41 <group> <seq> <len> <cmd...>; reply: 50 49 <type> ... [8..9] payload length,
//	[10] group, [11] seq|80, [12] status, [13..14] millivolts (little endian).
//	Group 0E "02 E1 01" switches the dongle to remote mode (it then forwards to the headset),
//	group 06 "01 00 31" asks for the battery, "02 E1 00" switches back.
//
// Two dongle revisions frame it differently:
//
//	1532:0550 (YS-Tech): 02 80 <len> <crc lo> <crc hi> <PA...>, CRC-16/XMODEM over the whole report;
//	  every write is acknowledged through GetInputReport(02): 'O' = accepted, 'F' = busy.
//	  Replies: input report 02 <len> <PI frames>.
//	1532:0552 (Macronix): "01 40" must be answered with "01 40 01 01" first, then
//	  01 80 <len> <PA...>; replies: 01 80 <len> <PI frames>.
//
// Protocol facts from mehdibouchami/razer-barracuda-x-battery and qu1ncky/BatteryTray (both MIT).
// The headset is asked every 5 minutes only.

const (
	pidBarracudaYS  = 0x0550
	pidBarracudaMXC = 0x0552
)

func barracudaModel(h hidInfo) (ssModel, bool) {
	if (h.PID == pidBarracudaYS || h.PID == pidBarracudaMXC) && h.UsagePage == 0xFF00 && h.OutLen >= 32 && h.InLen >= 32 {
		return ssModel{name: "Barracuda X", brand: "Razer", p: &pBarracuda}, true
	}
	return ssModel{}, false
}

var pBarracuda = ssProto{kind: KindHeadset, iface: -1, page: 0xFF00, noTransport: true,
	query: g435Throttled(barracudaRead, 5*time.Minute, time.Minute, 2*time.Minute, nil)}

// paFrames splits the "PI" frames out of one input report (10-byte header, then the payload).
func paFrames(r []byte, offset, length int) [][]byte {
	var out [][]byte
	end := offset + length
	if end > len(r) {
		end = len(r)
	}
	for pos := offset; pos+10 <= end; {
		if r[pos] != 0x50 || r[pos+1] != 0x49 {
			break
		}
		fe := pos + 10 + (int(r[pos+8]) | int(r[pos+9])<<8)
		if fe > end {
			break
		}
		out = append(out, r[pos:fe])
		pos = fe
	}
	return out
}

// barracudaFrames returns the PI frames of an input report of either dongle revision.
func barracudaFrames(r []byte, ys bool) [][]byte {
	if ys {
		if len(r) >= 2 && r[0] == 0x02 && int(r[1]) <= len(r)-2 {
			return paFrames(r, 2, int(r[1]))
		}
		return nil
	}
	if len(r) >= 3 && r[0] == 0x01 && r[1] == 0x80 && int(r[2]) <= len(r)-3 {
		return paFrames(r, 3, int(r[2]))
	}
	return nil
}

// barracudaEvaluate: lowest voltage of the samples (without the outliers) and whether a charger is
// connected: on battery the samples sit within a few millivolts, on the charger they swing.
func barracudaEvaluate(samples []int) (mv int, charging bool) {
	s := append([]int(nil), samples...)
	sort.Ints(s)
	trim := 0
	if len(s) >= 5 {
		trim = 1
	}
	low, high := s[trim], s[len(s)-1-trim]
	return low, high-low >= 12 || low >= 4180
}

func barracudaRead(c hidInfo) (ssResult, []byte, bool) {
	ys := c.PID == pidBarracudaYS
	if c.OutLen < 32 || c.InLen < 32 {
		return ssResult{}, nil, false
	}
	t, err := newTransport("", 0, 0, c.Path, c.InLen, c.OutLen)
	if err != nil {
		return ssResult{}, nil, false
	}
	defer t.Close()
	var fh windows.Handle
	if ys {
		fh, err = openHID(c.Path, windows.GENERIC_READ|windows.GENERIC_WRITE, false)
		if err != nil {
			return ssResult{}, nil, false
		}
		defer windows.CloseHandle(fh)
	}
	seq := byte(0)
	race := func(group byte, body ...byte) ([]byte, bool) {
		seq = seq%127 + 1
		pkt := append([]byte{0x50, 0x41, group, seq}, body...)
		out := make([]byte, c.OutLen)
		t.drain()
		if ys {
			out[0], out[1], out[2] = 0x02, 0x80, byte(len(pkt))
			copy(out[5:], pkt)
			crc := crc16XModem(out)
			out[3], out[4] = byte(crc), byte(crc>>8)
			accepted := false
			for try := 0; try < 5 && !accepted; try++ {
				if try > 0 {
					time.Sleep(50 * time.Millisecond)
				}
				if t.write(t.long, out) != nil {
					return nil, false
				}
				st := make([]byte, c.InLen)
				st[0] = 0x02
				if ok, _, _ := pHidD_GetInputReport.Call(uintptr(fh), uintptr(unsafe.Pointer(&st[0])), uintptr(len(st))); ok == 0 {
					return nil, false
				}
				switch st[1] {
				case 'O':
					accepted = true
				case 'F': // busy: once more
				default:
					return nil, false
				}
			}
			if !accepted {
				return nil, false
			}
		} else {
			out[0], out[1], out[2] = 0x01, 0x80, byte(len(pkt))
			copy(out[3:], pkt)
			if t.write(t.long, out) != nil {
				return nil, false
			}
		}
		var reply []byte
		_, ok := t.recv(800*time.Millisecond, func(r []byte) bool {
			for _, f := range barracudaFrames(r, ys) {
				if len(f) >= 13 && f[10] == group && f[11] == 0x80|seq {
					reply = f
					return true
				}
			}
			return false
		})
		return reply, ok
	}
	if !ys { // Macronix bridge: "app mode" handshake
		out := make([]byte, c.OutLen)
		out[0], out[1] = 0x01, 0x40
		t.drain()
		if t.write(t.long, out) != nil {
			return ssResult{}, nil, false
		}
		m, ok := t.recv(800*time.Millisecond, func(r []byte) bool { return len(r) >= 4 && r[0] == 0x01 && r[1] == 0x40 })
		if !ok || m[2] != 0x01 || m[3] != 0x01 {
			return ssResult{}, nil, false
		}
	}
	// Remote mode: the dongle forwards to the headset. In local mode it answers the battery
	// question itself with a meaningless value.
	if r, ok := race(0x0E, 0x02, 0xE1, 0x01); !ok || r[12] != 0x00 {
		return ssResult{}, nil, false
	}
	defer race(0x0E, 0x02, 0xE1, 0x00) // always back to local mode
	var samples []int
	for i := 0; i < 5; i++ {
		if i > 0 {
			time.Sleep(350 * time.Millisecond)
		}
		r, ok := race(0x06, 0x01, 0x00, 0x31)
		if !ok {
			if i >= 1 && len(samples) == 0 {
				break // headset is off: no point in asking five times
			}
			continue
		}
		if len(r) < 15 || r[12] != 0x00 {
			continue
		}
		if mv := int(r[13]) | int(r[14])<<8; mv >= 2500 && mv <= 4500 {
			samples = append(samples, mv)
		}
	}
	if len(samples) == 0 {
		return ssResult{offline: true}, nil, true // dongle is there, headset is off or not linked
	}
	mv, charging := barracudaEvaluate(samples)
	return ssResult{pct: g435Percent(mv), charging: charging && mv < 4195}, []byte{byte(mv), byte(mv >> 8)}, true
}
