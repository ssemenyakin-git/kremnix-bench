package sysinfo

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// parseProcessorCores reads a GetLogicalProcessorInformationEx buffer
// filtered to RelationProcessorCore. The highest EfficiencyClass is the
// performance group; every lower class counts as an efficiency core.
// ok is false when the buffer does not describe a hybrid CPU.
func parseProcessorCores(buf []byte) (p, e int, ok bool) {
	counts := map[byte]int{}
	for len(buf) >= 10 {
		size := binary.LittleEndian.Uint32(buf[4:8])
		if size < 10 || int(size) > len(buf) {
			break
		}
		rel := binary.LittleEndian.Uint32(buf[0:4])
		if rel == 0 {
			counts[buf[9]]++
		}
		buf = buf[size:]
	}
	if len(counts) < 2 {
		return 0, 0, false
	}
	var maxClass byte
	for class := range counts {
		if class > maxClass {
			maxClass = class
		}
	}
	p = counts[maxClass]
	for class, n := range counts {
		if class != maxClass {
			e += n
		}
	}
	if p < 1 || e < 1 {
		return 0, 0, false
	}
	return p, e, true
}

// parseCPUList reads a Linux cpulist such as "0-3,8,10-11".
func parseCPUList(s string) []int {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	var out []int
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if i := strings.IndexByte(part, '-'); i >= 0 {
			a, errA := strconv.Atoi(part[:i])
			b, errB := strconv.Atoi(part[i+1:])
			if errA != nil || errB != nil || a > b || b-a > 4096 {
				continue
			}
			for n := a; n <= b; n++ {
				out = append(out, n)
			}
			continue
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			continue
		}
		out = append(out, n)
	}
	return out
}

type logicalCPU struct {
	id      int
	pkg     string
	core    string
	topoOK  bool
	khz     uint64
	hasKHz  bool
	class   int
	hasType bool
}

func (c logicalCPU) key() string {
	return c.pkg + ":" + c.core
}

func readLinuxCPU(root string) (pCores, eCores, maxMHz int, hybrid, hasMHz bool) {
	cpus := scanLogical(root)
	maxMHz, hasMHz = maxFreqMHz(cpus)
	if p, e, ok := hybridFromPMU(root, cpus); ok {
		return p, e, maxMHz, true, hasMHz
	}
	if p, e, ok := hybridFromTypes(cpus); ok {
		return p, e, maxMHz, true, hasMHz
	}
	if p, e, ok := hybridFromFreq(cpus); ok {
		return p, e, maxMHz, true, hasMHz
	}
	return 0, 0, maxMHz, false, hasMHz
}

func scanLogical(root string) []logicalCPU {
	cpuRoot := filepath.Join(root, "devices", "system", "cpu")
	entries, err := os.ReadDir(cpuRoot)
	if err != nil {
		return nil
	}
	var out []logicalCPU
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, "cpu") {
			continue
		}
		id, err := strconv.Atoi(name[3:])
		if err != nil {
			continue
		}
		dir := filepath.Join(cpuRoot, name)
		cpu := logicalCPU{id: id}
		pkg, errP := os.ReadFile(filepath.Join(dir, "topology", "physical_package_id"))
		core, errC := os.ReadFile(filepath.Join(dir, "topology", "core_id"))
		if errP == nil && errC == nil {
			cpu.pkg = strings.TrimSpace(string(pkg))
			cpu.core = strings.TrimSpace(string(core))
			cpu.topoOK = cpu.pkg != "" && cpu.core != ""
		}
		if khz, ok := readFreqKHz(dir); ok {
			cpu.khz = khz
			cpu.hasKHz = true
		}
		if class, ok := readCoreType(dir); ok {
			cpu.class = class
			cpu.hasType = true
		}
		out = append(out, cpu)
	}
	return out
}

func readFreqKHz(cpuDir string) (uint64, bool) {
	for _, name := range []string{"cpuinfo_max_freq", "scaling_max_freq"} {
		b, err := os.ReadFile(filepath.Join(cpuDir, "cpufreq", name))
		if err != nil {
			continue
		}
		n, err := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
		if err != nil || n == 0 {
			continue
		}
		return n, true
	}
	return 0, false
}

func readCoreType(cpuDir string) (int, bool) {
	b, err := os.ReadFile(filepath.Join(cpuDir, "topology", "core_type"))
	if err != nil {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		return 0, false
	}
	return n, true
}

func maxFreqMHz(cpus []logicalCPU) (int, bool) {
	var max uint64
	for _, c := range cpus {
		if c.hasKHz && c.khz > max {
			max = c.khz
		}
	}
	if max == 0 {
		return 0, false
	}
	mhz := int((max + 500) / 1000)
	if mhz < 1 || mhz > 20000 {
		return 0, false
	}
	return mhz, true
}

func hybridFromPMU(root string, cpus []logicalCPU) (int, int, bool) {
	coreList := firstText(
		filepath.Join(root, "devices", "cpu_core", "cpus"),
		filepath.Join(root, "bus", "event_source", "devices", "cpu_core", "cpus"),
	)
	atom := firstText(
		filepath.Join(root, "devices", "cpu_atom", "cpus"),
		filepath.Join(root, "bus", "event_source", "devices", "cpu_atom", "cpus"),
	)
	low := firstText(
		filepath.Join(root, "devices", "cpu_lowpower", "cpus"),
		filepath.Join(root, "bus", "event_source", "devices", "cpu_lowpower", "cpus"),
	)
	if coreList == "" || (atom == "" && low == "") {
		return 0, 0, false
	}
	byID := indexCPUs(cpus)
	pSet, okP := physicalSet(byID, parseCPUList(coreList))
	eIDs := append(parseCPUList(atom), parseCPUList(low)...)
	eSet, okE := physicalSet(byID, eIDs)
	if !okP || !okE {
		return 0, 0, false
	}
	for k := range pSet {
		delete(eSet, k)
	}
	if len(pSet) < 1 || len(eSet) < 1 {
		return 0, 0, false
	}
	return len(pSet), len(eSet), true
}

func hybridFromTypes(cpus []logicalCPU) (int, int, bool) {
	classes := map[string]int{}
	saw := false
	for _, c := range cpus {
		if !c.hasType {
			continue
		}
		if !c.topoOK {
			return 0, 0, false
		}
		saw = true
		if prev, ok := classes[c.key()]; ok && prev != c.class {
			return 0, 0, false
		}
		classes[c.key()] = c.class
	}
	if !saw || len(classes) < 2 {
		return 0, 0, false
	}
	intelCPUID := false
	for _, class := range classes {
		if class == 0x20 || class == 0x40 {
			intelCPUID = true
			break
		}
	}
	p, e := 0, 0
	for _, class := range classes {
		switch {
		case intelCPUID && class == 0x40:
			p++
		case intelCPUID && (class == 0x20):
			e++
		case !intelCPUID && class == 1:
			p++
		case !intelCPUID && (class == 2 || class == 3):
			e++
		}
	}
	if p < 1 || e < 1 {
		return 0, 0, false
	}
	return p, e, true
}

// freqGapKHz is large enough to ignore per-core turbo bins and small
// enough to separate the usual P-core and E-core ceilings.
const freqGapKHz = 400_000

func hybridFromFreq(cpus []logicalCPU) (int, int, bool) {
	freq := map[string]uint64{}
	for _, c := range cpus {
		if !c.topoOK || !c.hasKHz {
			continue
		}
		if prev, ok := freq[c.key()]; !ok || c.khz > prev {
			freq[c.key()] = c.khz
		}
	}
	if len(freq) < 2 {
		return 0, 0, false
	}
	var max, min uint64
	first := true
	for _, khz := range freq {
		if first || khz > max {
			max = khz
		}
		if first || khz < min {
			min = khz
		}
		first = false
	}
	if max < min || max-min < freqGapKHz {
		return 0, 0, false
	}
	p, e := 0, 0
	for _, khz := range freq {
		if khz+freqGapKHz >= max {
			p++
		} else {
			e++
		}
	}
	if p < 1 || e < 1 {
		return 0, 0, false
	}
	return p, e, true
}

func indexCPUs(cpus []logicalCPU) map[int]logicalCPU {
	out := make(map[int]logicalCPU, len(cpus))
	for _, c := range cpus {
		out[c.id] = c
	}
	return out
}

func physicalSet(byID map[int]logicalCPU, ids []int) (map[string]struct{}, bool) {
	if len(ids) == 0 {
		return nil, false
	}
	out := map[string]struct{}{}
	for _, id := range ids {
		cpu, ok := byID[id]
		if !ok || !cpu.topoOK {
			return nil, false
		}
		out[cpu.key()] = struct{}{}
	}
	if len(out) == 0 {
		return nil, false
	}
	return out, true
}

func firstText(paths ...string) string {
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		s := strings.TrimSpace(string(b))
		if s != "" {
			return s
		}
	}
	return ""
}
