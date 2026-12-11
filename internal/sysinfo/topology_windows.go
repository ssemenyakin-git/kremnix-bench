//go:build windows

package sysinfo

import (
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func hybridCores() (int, int, bool) {
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	proc := kernel32.NewProc("GetLogicalProcessorInformationEx")
	var n uint32
	// RelationProcessorCore = 0. The first call returns the byte count.
	_, _, _ = proc.Call(0, 0, uintptr(unsafe.Pointer(&n)))
	if n < 10 || n > 1<<20 {
		return 0, 0, false
	}
	buf := make([]byte, n)
	r, _, _ := proc.Call(0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if r == 0 || int(n) > len(buf) {
		return 0, 0, false
	}
	return parseProcessorCores(buf[:n])
}

func cpuMaxMHz() (int, bool) {
	if mhz, ok := mhzFromPowerInfo(); ok {
		return mhz, true
	}
	return mhzFromRegistry()
}

type processorPowerInfo struct {
	Number           uint32
	MaxMhz           uint32
	CurrentMhz       uint32
	MhzLimit         uint32
	MaxIdleState     uint32
	CurrentIdleState uint32
}

func mhzFromPowerInfo() (int, bool) {
	n := runtime.NumCPU()
	if n < 1 {
		n = 1
	}
	buf := make([]processorPowerInfo, n)
	proc := windows.NewLazySystemDLL("powrprof.dll").NewProc("CallNtPowerInformation")
	// ProcessorInformation = 11. A zero NTSTATUS is success.
	r, _, _ := proc.Call(
		11,
		0,
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)*int(unsafe.Sizeof(buf[0]))),
	)
	if r != 0 {
		return 0, false
	}
	var max uint32
	for _, row := range buf {
		if row.MaxMhz > max {
			max = row.MaxMhz
		}
	}
	if max < 1 || max > 20000 {
		return 0, false
	}
	return int(max), true
}

func mhzFromRegistry() (int, bool) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, registry.QUERY_VALUE)
	if err != nil {
		return 0, false
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("~MHz")
	if err != nil || v < 1 || v > 20000 {
		return 0, false
	}
	return int(v), true
}
