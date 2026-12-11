//go:build windows

package sysinfo

import (
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func cpuBrand() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	s, _, err := k.GetStringValue("ProcessorNameString")
	if err != nil {
		return ""
	}
	return s
}

// memoryStatusEx matches Windows MEMORYSTATUSEX. x/sys does not export
// this call in the version this module pins, so the proc is invoked directly.
type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

var globalMemoryStatusEx = windows.NewLazySystemDLL("kernel32.dll").NewProc("GlobalMemoryStatusEx")

func ramBytes() uint64 {
	var m memoryStatusEx
	if unsafe.Sizeof(m) != 64 {
		return 0
	}
	m.Length = uint32(unsafe.Sizeof(m))
	r, _, _ := globalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&m)))
	if r == 0 {
		return 0
	}
	return m.TotalPhys
}

func gpuName() string {
	const base = `SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}`
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, base, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return ""
	}
	defer k.Close()
	names, err := k.ReadSubKeyNames(-1)
	if err != nil {
		return ""
	}
	var basic string
	for _, name := range names {
		if len(name) != 4 {
			continue
		}
		sub, err := registry.OpenKey(k, name, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		desc, _, err := sub.GetStringValue("DriverDesc")
		sub.Close()
		if err != nil {
			continue
		}
		desc = strings.TrimSpace(desc)
		if desc == "" {
			continue
		}
		low := strings.ToLower(desc)
		if strings.Contains(low, "basic display") || strings.Contains(low, "remote display") {
			if basic == "" {
				basic = desc
			}
			continue
		}
		return desc
	}
	return basic
}
