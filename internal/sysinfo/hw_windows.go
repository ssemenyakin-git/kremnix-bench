//go:build windows

package sysinfo

import (
	"context"
	"encoding/binary"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func collectHardware() (hw Hardware) {
	defer func() { recover() }()
	hw.OSName, hw.OSVersion = readWindowsOS()
	out, err := runPowerShell(windowsDrive())
	var wmi []AdapterMem
	if err == nil {
		text := DecodeCmdOut(out)
		if extractJSON(text) != "" {
			mods, model, kind, gpus := ParseWindowsHW(text)
			hw.Modules = mods
			hw.SetModules = true
			hw.DiskModel = model
			hw.DiskType = kind
			wmi = gpus
		}
	}
	hw.GPUSharedGB = SharedGB(MergeAdapterMemory(registryAdapterMemory(), wmi))
	return hw
}

func RefreshMemory() (Hardware, bool) { return Hardware{}, false }

func readWindowsOS() (string, string) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE)
	if err != nil {
		return "", ""
	}
	defer k.Close()
	product, _, _ := k.GetStringValue("ProductName")
	display, _, _ := k.GetStringValue("DisplayVersion")
	build, _, _ := k.GetStringValue("CurrentBuild")
	if strings.TrimSpace(build) == "" {
		build, _, _ = k.GetStringValue("CurrentBuildNumber")
	}
	ubr := ""
	if n, _, err := k.GetIntegerValue("UBR"); err == nil {
		ubr = strconv.FormatUint(n, 10)
	}
	return FormatWindowsOS(product, display, build, ubr)
}

func windowsDrive() string {
	dir := os.TempDir()
	if len(dir) >= 2 && dir[1] == ':' {
		c := dir[0]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		if c >= 'A' && c <= 'Z' {
			return string(c)
		}
	}
	return "C"
}

func runPowerShell(drive string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", winHWScript)
	cmd.SysProcAttr = &windows.SysProcAttr{
		HideWindow:    true,
		CreationFlags: windows.CREATE_NO_WINDOW,
	}
	cmd.Env = append(os.Environ(), "KREMNIX_DRIVE="+drive)
	return cmd.Output()
}

const winHWScript = `
$ErrorActionPreference = 'SilentlyContinue'
[Console]::OutputEncoding = New-Object System.Text.UTF8Encoding $false
$mem = @()
Get-CimInstance Win32_PhysicalMemory | ForEach-Object {
  $mem += [PSCustomObject]@{
    capacity = [double]$_.Capacity
    smbios = [int]$_.SMBIOSMemoryType
    memtype = [int]$_.MemoryType
    cfg = [int]$_.ConfiguredClockSpeed
    speed = [int]$_.Speed
    vendor = [string]$_.Manufacturer
  }
}
$gpus = @()
Get-CimInstance Win32_VideoController | ForEach-Object {
  if ($_.Name) {
    $gpus += [PSCustomObject]@{ name = [string]$_.Name; ram = [double]$_.AdapterRAM }
  }
}
$letter = 'C'
if ($env:KREMNIX_DRIVE -match '^[A-Za-z]$') { $letter = $env:KREMNIX_DRIVE.Substring(0,1).ToUpper() }
$disk = $null
try {
  $part = Get-Partition -DriveLetter $letter | Select-Object -First 1
  if ($null -ne $part) {
    $pd = Get-PhysicalDisk | Where-Object { $_.DeviceId -eq [string]$part.DiskNumber } | Select-Object -First 1
    if ($null -ne $pd) {
      $disk = [PSCustomObject]@{
        model = [string]$pd.FriendlyName
        media = [string]$pd.MediaType
        bus = [string]$pd.BusType
        spindle = [int]$pd.SpindleSpeed
      }
    }
  }
} catch {}
if ($null -eq $disk) {
  try {
    $code = [int][char]$letter
    $part = Get-CimInstance -Namespace root/Microsoft/Windows/Storage -ClassName MSFT_Partition | Where-Object { $_.DriveLetter -eq $code } | Select-Object -First 1
    if ($null -ne $part) {
      $pd = Get-CimInstance -Namespace root/Microsoft/Windows/Storage -ClassName MSFT_PhysicalDisk | Where-Object { $_.DeviceId -eq [string]$part.DiskNumber } | Select-Object -First 1
      if ($null -ne $pd) {
        $spindle = 0
        try { $spindle = [int]$pd.SpindleSpeed } catch {}
        $disk = [PSCustomObject]@{
          model = [string]$pd.FriendlyName
          media = [string]$pd.MediaType
          bus = [string]$pd.BusType
          spindle = $spindle
        }
      }
    }
  } catch {}
}
[PSCustomObject]@{ memory = @($mem); gpus = @($gpus); disk = $disk } | ConvertTo-Json -Compress -Depth 4
`

func registryAdapterMemory() []AdapterMem {
	seen := map[string]bool{}
	var out []AdapterMem
	bases := []string{
		`SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}`,
		`SYSTEM\ControlSet001\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}`,
	}
	for _, base := range bases {
		out = append(out, readGPUClass(base, seen)...)
	}
	return out
}

func readGPUClass(base string, seen map[string]bool) []AdapterMem {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, base, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return nil
	}
	defer k.Close()
	names, err := k.ReadSubKeyNames(-1)
	if err != nil {
		return nil
	}
	var out []AdapterMem
	for _, name := range names {
		if len(name) != 4 {
			continue
		}
		sub, err := registry.OpenKey(k, name, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		desc, _, err := sub.GetStringValue("DriverDesc")
		bytes := qwordMemory(sub)
		sub.Close()
		if err != nil {
			continue
		}
		desc = strings.TrimSpace(desc)
		key := strings.ToLower(desc)
		if desc == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, AdapterMem{Name: desc, Bytes: bytes})
	}
	return out
}

func qwordMemory(sub registry.Key) uint64 {
	if n, _, err := sub.GetIntegerValue("HardwareInformation.qwMemorySize"); err == nil && n > 0 {
		return n
	}
	b, _, err := sub.GetBinaryValue("HardwareInformation.qwMemorySize")
	if err != nil || len(b) < 8 {
		return 0
	}
	return binary.LittleEndian.Uint64(b[:8])
}
