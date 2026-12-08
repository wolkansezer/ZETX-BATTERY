//go:build windows

package main

import (
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ---------------- Rongyuan (RY) 2.4 GHz receivers ----------------
//
// Used by Attack Shark, AJAZZ, Akko, Royuan and many other brands (VID 3151 and others). The
// receiver keeps the level of its paired mouse and keyboard and one status command returns both:
//
//	SetFeature [00 F7 00 ...] on interface 2 (vendor page FFFF, usage 2, 64-byte feature report)
//	GetFeature -> [00 canRead kbLevel mouseLevel kbOffline mouseOffline ...]   (offline: 0 = connected)
//
// It is the status question of the brands' own web driver (which sends it every 5 s); here it is
// sent every 30 s. Protocol facts and the receiver list: qu1ncky/BatteryTray (MIT).

var rongyuanReceivers = map[uint32]bool{}

func init() {
	for _, k := range []uint32{
		0x0DB0197E, 0x0DB08E9A, 0x145F0376, 0x145F038D, 0x14A5C045, 0x25AA2008, 0x25AA4008, 0x25AA4018, 0x31514011,
		0x31514014, 0x31514017, 0x31514021, 0x31514027, 0x3151402D, 0x31514038, 0x31515006, 0x31515007, 0x31515008,
		0x31515020, 0x31515026, 0x3151502B, 0x31515031, 0x31515037, 0x31515038, 0x3151503D, 0x3151503F, 0x31515040,
		0x31515042, 0x31515045, 0x3151504B, 0x3151504E, 0x31515050, 0x31515052, 0x31515055, 0x3151505A, 0x342DE3E0,
		0x342DE3E1, 0x342DE3E2, 0x342DE3E6, 0x342DE3E7, 0x342DE3E8, 0x342DE3F5, 0x342DE3F6, 0x342DE3F7, 0x342DE3FB,
		0x342DE3FC, 0x342DE3FD, 0x347AA302, 0x347AA305, 0x374AA205, 0x374AA217, 0x374AA220, 0x374AA223, 0x374AA226,
		0x374AA229, 0x374AA234, 0x374AA237, 0x374AA251, 0x374AA263, 0x374AA268, 0x374AA311, 0x374AA314, 0x374AA319,
		0x374AA322, 0x374AA329, 0x374AA355, 0x379A1804, 0x379A1807, 0x38A90002, 0x38EE0000, 0x38EE0002, 0x38EE0039,
		0x391D1A04, 0x391D1A08, 0x391D1A0E, 0x391D1A13, 0x391D1A25, 0x391D1A2B, 0x391D1A34, 0x391D2017, 0x391D2A05,
		0x39AB7000, 0x39AB7003, 0x39AB7006, 0x39AB7007, 0x39AB7008, 0x39AB7009, 0x38EE0004,
	} {
		rongyuanReceivers[k] = true
	}
}

func rongyuanReceiver(vid, pid uint16) bool {
	return rongyuanReceivers[uint32(vid)<<16|uint32(pid)]
}

func rongyuanModel(h hidInfo) (ssModel, bool) {
	if !rongyuanReceiver(h.VID, h.PID) || h.UsagePage != 0xFFFF || h.Usage != 2 || h.FeatLen < 8 || ifaceNum(h.Path) != 2 {
		return ssModel{}, false
	}
	name := strings.TrimSpace(h.Product)
	if name == "" {
		name = "2.4G kablosuz cihaz"
	}
	k := kindFromName(name)
	if k == KindOther {
		k = KindMouse
	}
	return ssModel{name: name, brand: "", p: &pRongyuan, kind: k, kindSet: true}, true
}

// ssSlot lets one receiver show up as something else than its model says: the Rongyuan receiver
// has a mouse and a keyboard slot, and only the reply tells which one is in use.
type ssSlot struct {
	kind  Kind
	name  string   // "" = keep the model's name
	extra *ssExtra // second device on the same receiver
}

type ssExtra struct {
	name string
	kind Kind
	res  ssResult
}

type ryEntry struct {
	res  ssResult
	raw  []byte
	ok   bool
	miss int
	next time.Time
}

var (
	ssSlotMu sync.Mutex
	ssSlots  = map[string]ssSlot{}
	ryCache  = map[string]ryEntry{}
)

func slotFor(key string) (ssSlot, bool) {
	ssSlotMu.Lock()
	defer ssSlotMu.Unlock()
	s, ok := ssSlots[key]
	return s, ok
}

var pRongyuan = ssProto{kind: KindMouse, iface: 2, page: 0xFFFF, noTransport: true, query: rongyuanQuery}

func rongyuanStatus(c hidInfo) ([]byte, bool) {
	h, err := openHID(c.Path, windows.GENERIC_READ|windows.GENERIC_WRITE, false)
	if err != nil {
		h, err = openHID(c.Path, 0, false)
		if err != nil {
			return nil, false
		}
	}
	defer windows.CloseHandle(h)
	for try := 0; try < 3; try++ {
		if try > 0 {
			time.Sleep(100 * time.Millisecond)
		}
		req := make([]byte, c.FeatLen)
		req[1] = 0xF7
		if ok, _, _ := pHidD_SetFeature.Call(uintptr(h), uintptr(unsafe.Pointer(&req[0])), uintptr(len(req))); ok == 0 {
			return nil, false
		}
		time.Sleep(20 * time.Millisecond)
		resp := make([]byte, c.FeatLen)
		if ok, _, _ := pHidD_GetFeature.Call(uintptr(h), uintptr(unsafe.Pointer(&resp[0])), uintptr(len(resp))); ok == 0 {
			continue
		}
		// all zeros would read as "both connected at 0%": the receiver has not filled the reply yet
		if resp[2]|resp[3]|resp[4]|resp[5]|resp[6] != 0 {
			return resp[:8], true
		}
	}
	return nil, false
}

// rongyuanParse reads the status reply: which slots are connected and their levels (0 = not known yet).
func rongyuanParse(r []byte) (mouseOn, kbOn bool, mouse, kb int) {
	if len(r) < 7 {
		return
	}
	level := func(b byte) int {
		if b >= 1 && b <= 100 {
			return int(b)
		}
		return 0
	}
	return r[5] == 0, r[4] == 0, level(r[3]), level(r[2])
}

func rongyuanQuery(d *ssDev, c hidInfo) (ssResult, []byte, bool) {
	ssSlotMu.Lock()
	e, have := ryCache[d.key]
	ssSlotMu.Unlock()
	if have && time.Now().Before(e.next) {
		return e.res, e.raw, e.ok
	}
	res, raw, ok := ssResult{}, []byte(nil), false
	wait := 2 * time.Minute // receiver silent
	if r, got := rongyuanStatus(c); got {
		raw = r
		mouseOn, kbOn, mouse, kb := rongyuanParse(r)
		slot := ssSlot{kind: KindMouse}
		kbName := "2.4G kablosuz klavye"
		if n := strings.ToLower(d.model.name); !strings.Contains(n, "mouse") && !strings.Contains(n, "8k") && !strings.Contains(n, "cihaz") {
			kbName = "" // the receiver is named after the keyboard
		}
		switch {
		case mouseOn && mouse > 0:
			res, ok = ssResult{pct: mouse}, true
			if kbOn && kb > 0 {
				slot.extra = &ssExtra{name: "2.4G kablosuz klavye", kind: KindKeyboard, res: ssResult{pct: kb}}
			}
		case kbOn && kb > 0:
			res, ok = ssResult{pct: kb}, true
			slot.kind, slot.name = KindKeyboard, kbName
		case !mouseOn && !kbOn:
			res, ok = ssResult{offline: true}, true
			if have {
				if old, was := slotFor(d.key); was {
					slot.kind, slot.name = old.kind, old.name // keep showing what it was
				}
			}
		}
		// connected but level 0: just woke up, not reported yet
		if ok {
			wait = 30 * time.Second
			ssSlotMu.Lock()
			ssSlots[d.key] = slot
			ssSlotMu.Unlock()
		} else {
			wait = 15 * time.Second
		}
	}
	miss := 0
	if !ok && have && e.ok && !e.res.offline && e.miss < 4 {
		res, raw, ok, miss = e.res, e.raw, true, e.miss+1 // a few empty replies do not hide a level we already know
	}
	ssSlotMu.Lock()
	ryCache[d.key] = ryEntry{res: res, raw: raw, ok: ok, miss: miss, next: time.Now().Add(wait)}
	ssSlotMu.Unlock()
	return res, raw, ok
}

// ---------------- I-CHIP keyboard receiver 056D:C077 ("Wireless Receiver") ----------------
//
// Shared 2.4 GHz receiver of MageGee Light75 / Light87, Yunzii B87, Ducky OK-M and other
// keyboards. Vendor collection FF00:0001, 64-byte reports, report ID 0A:
//
//	request  0A 05 00 ...            reply  0A 05 ... [14] = level in percent, [15] = volts x 10
//
// The receiver answers from its own memory (the level of the keyboard's last connect), so the
// keyboard itself is not woken. Asked every 2 minutes. Protocol facts: jordan-lee-code/yunzii-applet
// (MIT), also described by cngksy/wireless-battery.

const (
	vidIChip = 0x056D
	pidIChip = 0xC077
)

func ichipModel(h hidInfo) (ssModel, bool) {
	if h.VID != vidIChip || h.PID != pidIChip || h.UsagePage != 0xFF00 || h.Usage != 1 || h.InLen < 64 || h.OutLen < 64 {
		return ssModel{}, false
	}
	name := strings.TrimSpace(h.Product)
	if name == "" || strings.Contains(strings.ToLower(name), "receiver") {
		name = "2.4G kablosuz klavye"
	}
	return ssModel{name: name, brand: "", p: &pIChip, kind: KindKeyboard, kindSet: true}, true
}

func ichipParse(r []byte) (int, bool) {
	if len(r) > 14 && r[0] == 0x0A && r[1] == 0x05 && r[14] >= 1 && r[14] <= 100 {
		return int(r[14]), true
	}
	return 0, false
}

func ichipRead(c hidInfo) (ssResult, []byte, bool) {
	t, err := newTransport("", 0, 0, c.Path, c.InLen, c.OutLen)
	if err != nil {
		return ssResult{}, nil, false
	}
	defer t.Close()
	out := make([]byte, c.OutLen)
	out[0], out[1] = 0x0A, 0x05
	t.drain()
	if t.write(t.long, out) != nil {
		return ssResult{}, nil, false
	}
	pct := 0
	r, ok := t.recv(500*time.Millisecond, func(r []byte) bool {
		v, ok := ichipParse(r)
		pct = v
		return ok
	})
	if !ok {
		return ssResult{}, nil, false
	}
	return ssResult{pct: pct}, r[:16], true
}

var pIChip = ssProto{kind: KindKeyboard, iface: -1, page: 0xFF00, noTransport: true,
	query: g435Throttled(ichipRead, 2*time.Minute, 2*time.Minute, 2*time.Minute, nil)}
