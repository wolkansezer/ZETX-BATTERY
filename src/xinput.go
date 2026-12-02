//go:build windows

package main

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// XInput game controllers (Xbox and compatible 2.4 GHz pads): Windows' own XInputGetBatteryInformation.
// The API only reports four steps (empty / low / medium / full), so the percentage is approximate.

var (
	xinputDLL     = windows.NewLazySystemDLL("xinput1_4.dll")
	pXInputState  = xinputDLL.NewProc("XInputGetState")
	pXInputBattry = xinputDLL.NewProc("XInputGetBatteryInformation")
)

type xinputBattery struct {
	Type  byte // 0 disconnected, 1 wired, 2 alkaline, 3 NiMH, 0xFF unknown
	Level byte // 0 empty, 1 low, 2 medium, 3 full
}

func xinputDevices() []Device {
	if pXInputBattry.Find() != nil || pXInputState.Find() != nil {
		return nil
	}
	var out []Device
	for i := 0; i < 4; i++ {
		var state [16]byte
		if r, _, _ := pXInputState.Call(uintptr(i), uintptr(unsafe.Pointer(&state[0]))); r != 0 {
			continue // no controller in this slot
		}
		var b xinputBattery
		if r, _, _ := pXInputBattry.Call(uintptr(i), 0, uintptr(unsafe.Pointer(&b))); r != 0 {
			continue
		}
		logf("  xinput %d: tur=%d seviye=%d", i, b.Type, b.Level)
		if b.Type != 2 && b.Type != 3 {
			continue // wired, or the pad doesn't say
		}
		pct := [4]int{5, 25, 60, 100}[b.Level&3]
		out = append(out, Device{Key: fmt.Sprintf("xinput:%d", i), Name: fmt.Sprintf("XInput %d", i+1), Kind: KindGamepad,
			Percent: pct, Online: true, Source: "XInput"})
	}
	return out
}
