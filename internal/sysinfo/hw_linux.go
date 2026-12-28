//go:build linux

package sysinfo

import (
	"os"
	"os/exec"
	"strings"
	"time"
)

func collectHardware() (hw Hardware) {
	defer func() { recover() }()
	if b, err := os.ReadFile("/etc/os-release"); err == nil {
		hw.OSName = ParseOSRelease(string(b))
	}
	if b, err := runProbe("uname", "-r"); err == nil {
		hw.Kernel = strings.TrimSpace(string(b))
	}
	bin := dmidecodeBin()
	if os.Geteuid() == 0 && bin != "" {
		if out, err := runProbe(bin, "-t", "17"); err == nil {
			hw.Modules = ParseDMIMemory(string(out))
			hw.SetModules = true
		}
	}
	hw.SetMemoryMore = true
	hw.MemoryMore = os.Geteuid() != 0 && bin != ""
	hw.DiskModel, hw.DiskType = linuxDisk(os.TempDir())
	return hw
}

// RefreshMemory runs dmidecode, asking for a password through pkexec when
// the process is not already root. The benchmark never calls this.
func RefreshMemory() (Hardware, bool) {
	defer func() { recover() }()
	bin := dmidecodeBin()
	if bin == "" {
		return Hardware{}, false
	}
	var (
		out []byte
		err error
	)
	if os.Geteuid() == 0 {
		out, err = runProbe(bin, "-t", "17")
	} else {
		if _, lookErr := exec.LookPath("pkexec"); lookErr != nil {
			return Hardware{}, false
		}
		out, err = runFor(45*time.Second, "pkexec", bin, "-t", "17")
	}
	if err != nil && len(out) == 0 {
		return Hardware{}, false
	}
	mods := ParseDMIMemory(string(out))
	return Hardware{
		Modules:       mods,
		SetModules:    true,
		SetMemoryMore: true,
		MemoryMore:    false,
	}, true
}

func dmidecodeBin() string {
	if p, err := exec.LookPath("dmidecode"); err == nil {
		return p
	}
	for _, p := range []string{"/usr/sbin/dmidecode", "/sbin/dmidecode"} {
		st, err := os.Stat(p)
		if err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

func linuxDisk(dir string) (string, string) {
	src := ""
	if b, err := runProbe("findmnt", "-n", "-o", "SOURCE", "--target", dir); err == nil {
		src = CleanMountSource(string(b))
	}
	if src == "" || strings.Contains(src, "\n") {
		if b, err := runProbe("df", "-P", dir); err == nil {
			src = ParseDFDevice(string(b))
		}
	}
	src = strings.TrimSpace(src)
	if src == "" || src == "tmpfs" || src == "devtmpfs" || src == "overlay" {
		return "", ""
	}
	ancestor := ""
	if b, err := runProbe("lsblk", "-s", "-n", "-o", "NAME,TYPE", src); err == nil {
		ancestor = ParseDiskAncestor(string(b))
	}
	b, err := runProbe("lsblk", "-d", "-n", "-P", "-o", "NAME,MODEL,ROTA,TRAN")
	if err != nil {
		return "", ""
	}
	return PickBlock(ParseLSBLK(string(b)), src, ancestor)
}
