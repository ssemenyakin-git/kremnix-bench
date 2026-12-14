package sysinfo

import (
	"strings"
	"unicode/utf16"
)

// MachineVirtual reports a guest OS. HypervisorPresent by itself is not
// enough: Windows with Hyper-V or VBS sets that flag on real hardware.
// It counts only together with the Hyper-V model name "Virtual Machine".
func MachineVirtual(manufacturer, model string, hypervisorPresent bool) bool {
	model = strings.TrimSpace(model)
	if hypervisorPresent && strings.EqualFold(model, "Virtual Machine") {
		return true
	}
	blob := strings.ToLower(manufacturer + "\n" + model)
	for _, n := range []string{
		"vmware",
		"virtualbox",
		"qemu",
		"kvm",
		"xen",
		"hyper-v",
		"hyperv",
		"virtual",
	} {
		if strings.Contains(blob, n) {
			return true
		}
	}
	return false
}

// OnBatteryPMSet reads `pmset -g batt`. Only "Battery Power" counts.
func OnBatteryPMSet(out string) bool {
	low := strings.ToLower(out)
	return strings.Contains(low, "drawing from 'battery power'") ||
		strings.Contains(low, "drawing from battery power")
}

// MainsOnBattery is true when at least one AC supply was seen and none
// of them reported online=1. No AC supply means a desktop: not on battery.
func MainsOnBattery(online []string) bool {
	if len(online) == 0 {
		return false
	}
	for _, v := range online {
		if strings.TrimSpace(v) == "1" {
			return false
		}
	}
	return true
}

// DetectVirtOutput interprets systemd-detect-virt. "none" and an empty
// answer are not a VM. The bool is false when the tool gave no opinion.
func DetectVirtOutput(out string) (isVM bool, known bool) {
	s := strings.ToLower(strings.TrimSpace(out))
	if s == "" {
		return false, false
	}
	if s == "none" {
		return false, true
	}
	return true, true
}

// ParseWinProbe reads the labeled lines from the Windows WMI probe.
func ParseWinProbe(out string) (gpus []string, manufacturer, model string, hypervisor bool) {
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "GPU|"):
			gpus = append(gpus, strings.TrimSpace(strings.TrimPrefix(line, "GPU|")))
		case strings.HasPrefix(line, "MFG|"):
			manufacturer = strings.TrimSpace(strings.TrimPrefix(line, "MFG|"))
		case strings.HasPrefix(line, "MDL|"):
			model = strings.TrimSpace(strings.TrimPrefix(line, "MDL|"))
		case strings.HasPrefix(line, "HYP|"):
			hypervisor = strings.EqualFold(strings.TrimSpace(strings.TrimPrefix(line, "HYP|")), "true")
		}
	}
	return gpus, manufacturer, model, hypervisor
}

// DecodeCmdOut turns a Windows command pipe into a Go string.
// PowerShell often writes UTF-16 LE even after an encoding switch.
func DecodeCmdOut(b []byte) string {
	if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
		b = b[2:]
		return utf16LE(b)
	}
	if looksUTF16LE(b) {
		return utf16LE(b)
	}
	return string(b)
}

func looksUTF16LE(b []byte) bool {
	if len(b) < 8 || len(b)%2 != 0 {
		return false
	}
	zeros := 0
	samples := 0
	for i := 1; i < len(b); i += 2 {
		samples++
		if b[i] == 0 {
			zeros++
		}
	}
	return samples > 0 && zeros*2 >= samples
}

func utf16LE(b []byte) string {
	if len(b)%2 == 1 {
		b = b[:len(b)-1]
	}
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = uint16(b[i*2]) | uint16(b[i*2+1])<<8
	}
	return string(utf16.Decode(u))
}
