package sysinfo

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestParseProcessorCores(t *testing.T) {
	buf := append(coreRecord(0, 1), coreRecord(0, 1)...)
	buf = append(buf, coreRecord(0, 0)...)
	buf = append(buf, coreRecord(0, 0)...)
	p, e, ok := parseProcessorCores(buf)
	if !ok || p != 2 || e != 2 {
		t.Fatalf("p=%d e=%d ok=%v", p, e, ok)
	}
	if _, _, ok := parseProcessorCores(coreRecord(0, 1)); ok {
		t.Fatal("uniform cpu is not hybrid")
	}
	if _, _, ok := parseProcessorCores(nil); ok {
		t.Fatal("empty")
	}
}

func coreRecord(rel uint32, class byte) []byte {
	buf := make([]byte, 16)
	binary.LittleEndian.PutUint32(buf[0:4], rel)
	binary.LittleEndian.PutUint32(buf[4:8], 16)
	buf[8] = 1
	buf[9] = class
	return buf
}

func TestParseCPUList(t *testing.T) {
	got := parseCPUList("0-3,8,10-11\n")
	want := []int{0, 1, 2, 3, 8, 10, 11}
	if len(got) != len(want) {
		t.Fatal(got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatal(got)
		}
	}
	if parseCPUList("") != nil {
		t.Fatal("empty")
	}
	if parseCPUList("5-2") != nil {
		t.Fatal("backwards")
	}
}

func TestReadLinuxCPUHybridPMU(t *testing.T) {
	root := t.TempDir()
	writeCPU(t, root, 0, "0", "0", "4800000", "")
	writeCPU(t, root, 1, "0", "0", "4800000", "")
	writeCPU(t, root, 2, "0", "1", "4800000", "")
	writeCPU(t, root, 3, "0", "1", "4800000", "")
	writeCPU(t, root, 4, "0", "2", "4800000", "")
	writeCPU(t, root, 5, "0", "3", "4800000", "")
	writeFile(t, filepath.Join(root, "devices", "cpu_core", "cpus"), "0-3\n")
	writeFile(t, filepath.Join(root, "devices", "cpu_atom", "cpus"), "4-5\n")

	p, e, mhz, hybrid, hasMHz := readLinuxCPU(root)
	if !hybrid || p != 2 || e != 2 {
		t.Fatalf("hybrid p=%d e=%d ok=%v", p, e, hybrid)
	}
	if !hasMHz || mhz != 4800 {
		t.Fatalf("mhz %d %v", mhz, hasMHz)
	}
}

func TestReadLinuxCPUFreqAndType(t *testing.T) {
	root := t.TempDir()
	writeCPU(t, root, 0, "0", "0", "5100000", "1")
	writeCPU(t, root, 1, "0", "0", "5100000", "1")
	writeCPU(t, root, 2, "0", "1", "5100000", "2")
	writeCPU(t, root, 3, "0", "2", "5100000", "2")
	p, e, mhz, hybrid, _ := readLinuxCPU(root)
	if !hybrid || p != 1 || e != 2 || mhz != 5100 {
		t.Fatalf("type p=%d e=%d mhz=%d hybrid=%v", p, e, mhz, hybrid)
	}

	plain := t.TempDir()
	writeCPU(t, plain, 0, "0", "0", "4700000", "")
	writeCPU(t, plain, 1, "0", "0", "4700000", "")
	writeCPU(t, plain, 2, "0", "1", "4600000", "")
	p, e, mhz, hybrid, has := readLinuxCPU(plain)
	if hybrid || p != 0 || e != 0 || !has || mhz != 4700 {
		t.Fatalf("uniform p=%d e=%d mhz=%d hybrid=%v has=%v", p, e, mhz, hybrid, has)
	}

	split := t.TempDir()
	writeCPU(t, split, 0, "0", "0", "4800000", "")
	writeCPU(t, split, 1, "0", "1", "4800000", "")
	writeCPU(t, split, 2, "0", "2", "3500000", "")
	writeCPU(t, split, 3, "0", "3", "2500000", "")
	p, e, mhz, hybrid, _ = readLinuxCPU(split)
	if !hybrid || p != 2 || e != 2 || mhz != 4800 {
		t.Fatalf("freq p=%d e=%d mhz=%d hybrid=%v", p, e, mhz, hybrid)
	}
}

func TestReadLinuxCPUIntelCPUIDType(t *testing.T) {
	root := t.TempDir()
	writeCPU(t, root, 0, "0", "0", "", "64")
	writeCPU(t, root, 1, "0", "1", "", "32")
	p, e, _, hybrid, has := readLinuxCPU(root)
	if !hybrid || p != 1 || e != 1 || has {
		t.Fatalf("p=%d e=%d hybrid=%v has=%v", p, e, hybrid, has)
	}
}

func writeCPU(t *testing.T, root string, id int, pkg, core, khz, class string) {
	t.Helper()
	dir := filepath.Join(root, "devices", "system", "cpu", "cpu"+strconv.Itoa(id), "topology")
	writeFile(t, filepath.Join(dir, "physical_package_id"), pkg+"\n")
	writeFile(t, filepath.Join(dir, "core_id"), core+"\n")
	base := filepath.Join(root, "devices", "system", "cpu", "cpu"+strconv.Itoa(id))
	if khz != "" {
		writeFile(t, filepath.Join(base, "cpufreq", "cpuinfo_max_freq"), khz+"\n")
	}
	if class != "" {
		writeFile(t, filepath.Join(dir, "core_type"), class+"\n")
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
