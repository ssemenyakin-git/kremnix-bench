//go:build darwin

package sysinfo

import (
	"os"
	"runtime"
)

func collectHardware() (hw Hardware) {
	defer func() { recover() }()
	if b, err := runProbe("sw_vers"); err == nil {
		_, ver, build := ParseSWVers(string(b))
		hw.OSName = MacOSName(ver)
		hw.OSVersion = cleanText(build, 80)
	}
	if runtime.GOARCH == "arm64" {
		hw.Unified = true
	}
	if b, err := runProbe("system_profiler", "SPMemoryDataType", "-json"); err == nil {
		mods, _ := ParseMacProfile(b)
		hw.Modules = mods
		hw.SetModules = true
	}
	if b, err := runProbe("system_profiler", "SPNVMeDataType", "SPSerialATADataType", "-json"); err == nil {
		_, disks := ParseMacProfile(b)
		dev := ""
		if df, err := runProbe("df", "-P", os.TempDir()); err == nil {
			dev = ParseDFDevice(string(df))
		}
		hw.DiskModel, hw.DiskType = MatchMacDisk(disks, dev)
	}
	return hw
}

func RefreshMemory() (Hardware, bool) { return Hardware{}, false }
