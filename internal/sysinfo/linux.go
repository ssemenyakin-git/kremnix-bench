//go:build linux

package sysinfo

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func cpuBrand() string {
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return ""
	}
	return parseCPUBrand(string(b))
}

func ramBytes() uint64 {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	return parseMemTotal(string(b))
}

func gpuNames() []string {
	path, err := exec.LookPath("lspci")
	if err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "-mm").Output()
	if err != nil {
		return nil
	}
	return parseLSPCI(string(out))
}

func onBattery() bool {
	const root = "/sys/class/power_supply"
	entries, err := os.ReadDir(root)
	if err != nil {
		return false
	}
	var online []string
	for _, e := range entries {
		dir := filepath.Join(root, e.Name())
		if strings.ToLower(readTrim(filepath.Join(dir, "type"))) != "mains" {
			continue
		}
		online = append(online, readTrim(filepath.Join(dir, "online")))
	}
	return MainsOnBattery(online)
}

func isVM() bool {
	if vm, known := detectVirt(); known && vm {
		return true
	}
	return MachineVirtual(
		readTrim("/sys/class/dmi/id/sys_vendor"),
		readTrim("/sys/class/dmi/id/product_name"),
		false,
	)
}

func detectVirt() (bool, bool) {
	path, err := exec.LookPath("systemd-detect-virt")
	if err != nil {
		return false, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(ctx, path).Output()
	return DetectVirtOutput(string(out))
}

func readTrim(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
