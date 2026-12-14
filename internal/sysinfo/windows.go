//go:build windows

package sysinfo

import (
	"context"
	"os/exec"
	"strings"
	"sync"
	"time"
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

var (
	probeOnce sync.Once
	probeText string
	probeOK   bool
)

func gpuNames() []string {
	gpus, _, _, _, ok := winProbe()
	if ok && len(gpus) > 0 {
		return gpus
	}
	return registryGPUs()
}

func isVM() bool {
	_, mfg, model, hyp, ok := winProbe()
	if !ok {
		mfg, model = registryComputer()
		hyp = false
	}
	return MachineVirtual(mfg, model, hyp)
}

func onBattery() bool {
	var s systemPowerStatus
	r, _, _ := getSystemPowerStatus.Call(uintptr(unsafe.Pointer(&s)))
	if r == 0 {
		return false
	}
	// 0 offline, 1 online, 255 unknown. Only a confirmed unplugged AC line counts.
	return s.ACLineStatus == 0
}

type systemPowerStatus struct {
	ACLineStatus        byte
	BatteryFlag         byte
	BatteryLifePercent  byte
	SystemStatusFlag    byte
	BatteryLifeTime     uint32
	BatteryFullLifeTime uint32
}

var getSystemPowerStatus = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetSystemPowerStatus")

func winProbe() (gpus []string, manufacturer, model string, hypervisor, ok bool) {
	probeOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		script := strings.Join([]string{
			`[Console]::OutputEncoding = New-Object System.Text.UTF8Encoding $false`,
			`$OutputEncoding = [Console]::OutputEncoding`,
			`Get-CimInstance Win32_VideoController | ForEach-Object { if ($_.Name) { 'GPU|' + $_.Name } }`,
			`$c = Get-CimInstance Win32_ComputerSystem`,
			`if ($c) {`,
			`  'MFG|' + $c.Manufacturer`,
			`  'MDL|' + $c.Model`,
			`  'HYP|' + $c.HypervisorPresent`,
			`}`,
		}, "\n")
		cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
		cmd.SysProcAttr = &windows.SysProcAttr{
			HideWindow:    true,
			CreationFlags: windows.CREATE_NO_WINDOW,
		}
		out, err := cmd.Output()
		if err != nil && len(out) == 0 {
			return
		}
		probeText = DecodeCmdOut(out)
		probeOK = strings.Contains(probeText, "MFG|") || strings.Contains(probeText, "GPU|")
	})
	if !probeOK {
		return nil, "", "", false, false
	}
	gpus, manufacturer, model, hypervisor = ParseWinProbe(probeText)
	return gpus, manufacturer, model, hypervisor, true
}

func registryGPUs() []string {
	const base = `SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}`
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, base, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return nil
	}
	defer k.Close()
	names, err := k.ReadSubKeyNames(-1)
	if err != nil {
		return nil
	}
	var out []string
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
		if desc != "" {
			out = append(out, desc)
		}
	}
	return out
}

func registryComputer() (manufacturer, model string) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\BIOS`, registry.QUERY_VALUE)
	if err != nil {
		return "", ""
	}
	defer k.Close()
	manufacturer, _, _ = k.GetStringValue("SystemManufacturer")
	model, _, _ = k.GetStringValue("SystemProductName")
	return strings.TrimSpace(manufacturer), strings.TrimSpace(model)
}
