package sysinfo

import (
	"bufio"
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// RAMModule is one physical module, or the single unified pool on Apple Silicon.
type RAMModule struct {
	SizeGB float64 `json:"size_gb"`
	Type   string  `json:"type,omitempty"`
	MHz    int     `json:"mhz,omitempty"`
	Vendor string  `json:"vendor,omitempty"`
}

// Hardware is the optional detail collected in the background.
// SetModules is true when a probe actually ran, even if it found nothing.
type Hardware struct {
	OSName        string
	OSVersion     string
	Kernel        string
	Modules       []RAMModule
	SetModules    bool
	RAMType       string
	RAMMHz        int
	GPUSharedGB   float64
	DiskModel     string
	DiskType      string
	Unified       bool
	MemoryMore    bool
	SetMemoryMore bool
}

// AdapterMem is one GPU's reported memory. Bytes is already chosen
// (registry QWORD preferred over the capped AdapterRAM value).
type AdapterMem struct {
	Name  string
	Bytes uint64
}

// Apply merges a hardware probe into the machine description.
func (info *Info) Apply(hw Hardware) {
	if s := cleanText(hw.OSName, 80); s != "" {
		info.OSName = s
	}
	if hw.Kernel != "" {
		info.Kernel = cleanText(hw.Kernel, 80)
		info.OSVersion = cleanText("ядро "+info.Kernel, 80)
	} else if s := cleanText(hw.OSVersion, 80); s != "" {
		info.OSVersion = s
	}
	if hw.SetModules {
		info.RAMModules = sanitizeModules(hw.Modules)
		info.InstalledGB = installedGB(info.RAMModules)
		typ, mhz := SummarizeRAM(info.RAMModules)
		if typ != "" {
			info.RAMType = cleanText(typ, 24)
		}
		if mhz >= 200 && mhz <= 12000 {
			info.RAMMHz = mhz
		}
	}
	if s := cleanText(hw.RAMType, 24); s != "" {
		info.RAMType = s
	}
	if hw.RAMMHz >= 200 && hw.RAMMHz <= 12000 {
		info.RAMMHz = hw.RAMMHz
	}
	if hw.GPUSharedGB > 0 && hw.GPUSharedGB <= 256 {
		info.GPUSharedGB = roundGB(hw.GPUSharedGB)
	}
	if s := cleanText(hw.DiskModel, 120); s != "" {
		info.DiskModel = s
	}
	switch hw.DiskType {
	case "nvme", "sata_ssd", "hdd":
		info.DiskType = hw.DiskType
	}
	if hw.Unified {
		info.Unified = true
	}
	if hw.SetMemoryMore {
		info.MemoryMore = hw.MemoryMore && len(info.RAMModules) == 0
	}
}

// Clip trims and limits a text field the way the payload does.
func Clip(s string, max int) string { return cleanText(s, max) }

// ClipModules drops modules the server would not keep and caps the list at 8.
func ClipModules(mods []RAMModule) []RAMModule { return sanitizeModules(mods) }

func sanitizeModules(mods []RAMModule) []RAMModule {
	if len(mods) == 0 {
		return []RAMModule{}
	}
	out := make([]RAMModule, 0, len(mods))
	for _, m := range mods {
		m.SizeGB = roundGB(m.SizeGB)
		if m.SizeGB < 0.25 || m.SizeGB > 2048 {
			continue
		}
		m.Type = cleanText(m.Type, 24)
		m.Vendor = cleanText(m.Vendor, 40)
		if m.MHz < 200 || m.MHz > 12000 {
			m.MHz = 0
		}
		out = append(out, m)
		if len(out) == 8 {
			break
		}
	}
	return out
}

func installedGB(mods []RAMModule) float64 {
	var sum float64
	for _, m := range mods {
		sum += m.SizeGB
	}
	return roundGB(sum)
}

// SummarizeRAM picks the most common type and speed.
func SummarizeRAM(mods []RAMModule) (string, int) {
	return majorityString(mods, func(m RAMModule) string { return m.Type }),
		majorityInt(mods, func(m RAMModule) int { return m.MHz })
}

func majorityString(mods []RAMModule, pick func(RAMModule) string) string {
	best, bestN := "", 0
	seen := map[string]int{}
	for _, m := range mods {
		s := strings.TrimSpace(pick(m))
		if s == "" {
			continue
		}
		seen[s]++
		if seen[s] > bestN {
			best, bestN = s, seen[s]
		}
	}
	return best
}

func majorityInt(mods []RAMModule, pick func(RAMModule) int) int {
	best, bestN := 0, 0
	seen := map[int]int{}
	for _, m := range mods {
		n := pick(m)
		if n <= 0 {
			continue
		}
		seen[n]++
		if seen[n] > bestN {
			best, bestN = n, seen[n]
		}
	}
	return best
}

func roundGB(v float64) float64 {
	if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	r := math.Round(v*10) / 10
	if math.Abs(r-math.Round(r)) < 0.05 {
		return math.Round(r)
	}
	return r
}

func bytesToGB(n uint64) float64 {
	if n == 0 {
		return 0
	}
	return roundGB(float64(n) / (1024 * 1024 * 1024))
}

// FormatWindowsOS builds os_name and os_version from the NT CurrentVersion key.
// ProductName still says "Windows 10" on Windows 11; build 22000 and newer
// is Windows 11.
func FormatWindowsOS(product, display, build, ubr string) (name, version string) {
	product = strings.TrimSpace(product)
	display = strings.TrimSpace(display)
	build = strings.TrimSpace(build)
	ubr = strings.TrimSpace(ubr)
	if n, err := strconv.Atoi(build); err == nil && n >= 22000 {
		if strings.Contains(product, "Windows 10") && !strings.Contains(product, "Windows 11") {
			product = strings.Replace(product, "Windows 10", "Windows 11", 1)
		}
	}
	name = cleanText(product, 80)
	switch {
	case display != "" && build != "" && ubr != "":
		version = display + " (" + build + "." + ubr + ")"
	case display != "" && build != "":
		version = display + " (" + build + ")"
	case build != "" && ubr != "":
		version = build + "." + ubr
	case display != "":
		version = display
	default:
		version = build
	}
	version = cleanText(version, 80)
	return name, version
}

// MemoryKind maps a SMBIOS memory-type code. memoryType is the older
// Win32_PhysicalMemory.MemoryType field, used only when smbios is empty.
func MemoryKind(smbios, memoryType int) string {
	if s := smbiosName(smbios); s != "" {
		return s
	}
	return smbiosName(memoryType)
}

func smbiosName(code int) string {
	switch code {
	case 18:
		return "DDR"
	case 19:
		return "DDR2"
	case 24:
		return "DDR3"
	case 26:
		return "DDR4"
	case 27:
		return "LPDDR"
	case 28:
		return "LPDDR2"
	case 29:
		return "LPDDR3"
	case 30:
		return "LPDDR4"
	case 34:
		return "DDR5"
	case 35:
		return "LPDDR5"
	default:
		return ""
	}
}

// MemoryMHz prefers the configured clock and falls back to the rated speed.
func MemoryMHz(configured, speed int) int {
	if configured > 0 {
		return configured
	}
	if speed > 0 {
		return speed
	}
	return 0
}

// MapVendor trims a memory manufacturer and, when the string is a short
// JEDEC hex id, maps the common ones. Anything else is kept as written.
func MapVendor(s string) string {
	s = strings.Trim(strings.TrimSpace(s), "\x00")
	if s == "" {
		return ""
	}
	switch strings.ToLower(s) {
	case "unknown", "undefined", "none", "not specified", "manufacturer", "default string", "to be filled by o.e.m.":
		return ""
	}
	if name, ok := jedecName(s); ok {
		return name
	}
	return cleanText(s, 40)
}

func jedecName(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if m := jedecBank.FindStringSubmatch(s); m != nil {
		bank, _ := strconv.Atoi(m[1])
		if bank != 0 && bank != 1 {
			return "", false
		}
		id, err := strconv.ParseUint(m[2], 16, 8)
		if err != nil {
			return "", false
		}
		if name, ok := jedecBank0[byte(id)]; ok {
			return name, true
		}
		return "", false
	}
	hex := strings.TrimSpace(s)
	hex = strings.TrimPrefix(strings.TrimPrefix(hex, "0x"), "0X")
	if len(hex) < 4 || !isHex(hex) {
		return "", false
	}
	hex = hex[:4]
	hi, err1 := strconv.ParseUint(hex[:2], 16, 8)
	lo, err2 := strconv.ParseUint(hex[2:], 16, 8)
	if err1 != nil || err2 != nil || (hi == 0 && lo == 0) {
		return "", false
	}
	if name, ok := jedecBank0[byte(lo)]; ok {
		return name, true
	}
	return "", false
}

func isHex(s string) bool {
	for _, r := range s {
		if !unicode.Is(unicode.Hex_Digit, r) {
			return false
		}
	}
	return true
}

// Bank 0 of JEP106: the raw second byte as Windows and dmidecode print it.
var jedecBank0 = map[byte]string{
	0x0B: "Nanya",
	0x2C: "Micron",
	0x98: "Kingston",
	0xAD: "SK Hynix",
	0xC1: "Infineon",
	0xCE: "Samsung",
	0xFE: "Elpida",
}

var jedecBank = regexp.MustCompile(`(?i)bank\s+(\d+).*?0x([0-9a-f]{2})`)

// ParseOSRelease reads PRETTY_NAME from /etc/os-release.
func ParseOSRelease(text string) string {
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(key) != "PRETTY_NAME" {
			continue
		}
		return cleanText(unquoteRelease(val), 80)
	}
	return ""
}

func unquoteRelease(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
		if u, err := strconv.Unquote(v); err == nil {
			return u
		}
		return v[1 : len(v)-1]
	}
	return v
}

// BlockDev is one whole disk from lsblk.
type BlockDev struct {
	Name  string
	Model string
	ROTA  string
	TRAN  string
}

// ParseLSBLK reads `lsblk -d -P -o NAME,MODEL,ROTA,TRAN`.
func ParseLSBLK(out string) []BlockDev {
	var devs []BlockDev
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		kv := parseQuotedKV(line)
		name := kv["NAME"]
		if name == "" {
			continue
		}
		devs = append(devs, BlockDev{
			Name:  name,
			Model: kv["MODEL"],
			ROTA:  kv["ROTA"],
			TRAN:  kv["TRAN"],
		})
	}
	return devs
}

func parseQuotedKV(line string) map[string]string {
	out := map[string]string{}
	for i := 0; i < len(line); {
		for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
			i++
		}
		if i >= len(line) {
			break
		}
		eq := strings.IndexByte(line[i:], '=')
		if eq < 0 {
			break
		}
		key := line[i : i+eq]
		i += eq + 1
		if i >= len(line) || line[i] != '"' {
			break
		}
		i++
		var b strings.Builder
		for i < len(line) {
			if line[i] == '\\' && i+1 < len(line) {
				b.WriteByte(line[i+1])
				i += 2
				continue
			}
			if line[i] == '"' {
				i++
				break
			}
			b.WriteByte(line[i])
			i++
		}
		out[key] = b.String()
	}
	return out
}

// ClassifyBlock maps lsblk TRAN and ROTA to the API disk_type.
// nvme wins, ROTA=1 is a hard drive, everything else is a SATA SSD.
func ClassifyBlock(tran, rota string) string {
	tran = strings.ToLower(strings.TrimSpace(tran))
	rota = strings.TrimSpace(rota)
	if tran == "nvme" {
		return "nvme"
	}
	if rota == "1" || strings.EqualFold(rota, "true") {
		return "hdd"
	}
	return "sata_ssd"
}

// DeviceHolds reports whether whole-disk name owns the mounted device.
func DeviceHolds(diskName, source string) bool {
	src := strings.TrimPrefix(strings.TrimSpace(source), "/dev/")
	name := strings.TrimPrefix(strings.TrimSpace(diskName), "/dev/")
	if src == "" || name == "" {
		return false
	}
	if src == name {
		return true
	}
	if !strings.HasPrefix(src, name) {
		return false
	}
	rest := src[len(name):]
	if rest == "" {
		return true
	}
	if strings.Contains(name, "nvme") || strings.Contains(name, "mmcblk") || strings.Contains(name, "nbd") {
		return strings.HasPrefix(rest, "p")
	}
	return rest[0] >= '0' && rest[0] <= '9'
}

// PickBlock chooses the disk that contains source (or an ancestor name
// such as the PKNAME of a logical volume).
func PickBlock(devs []BlockDev, source, ancestor string) (model, kind string) {
	want := strings.TrimSpace(ancestor)
	if want == "" {
		want = source
	}
	for _, d := range devs {
		if DeviceHolds(d.Name, want) || (ancestor != "" && d.Name == strings.TrimPrefix(ancestor, "/dev/")) {
			return cleanText(d.Model, 120), ClassifyBlock(d.TRAN, d.ROTA)
		}
	}
	return "", ""
}

// ParseDiskAncestor reads `lsblk -s -n -o NAME,TYPE` and returns the
// whole-disk name, if one is listed.
func ParseDiskAncestor(out string) string {
	var disk string
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && f[1] == "disk" {
			disk = f[0]
		}
	}
	return disk
}

// ParseDMIMemory reads `dmidecode -t 17`.
func ParseDMIMemory(out string) []RAMModule {
	var mods []RAMModule
	for _, block := range splitDMIDevices(out) {
		kv := map[string]string{}
		sc := bufio.NewScanner(strings.NewReader(block))
		for sc.Scan() {
			k, v, ok := splitKV(sc.Text())
			if ok && k != "" {
				kv[k] = v
			}
		}
		sz := parseCapacity(kv["Size"])
		if sz <= 0 {
			continue
		}
		typ := strings.TrimSpace(kv["Type"])
		if strings.EqualFold(typ, "Unknown") || strings.EqualFold(typ, "Other") {
			typ = ""
		}
		mhz := ParseSpeed(kv["Configured Memory Speed"])
		if mhz == 0 {
			mhz = ParseSpeed(kv["Speed"])
		}
		mods = append(mods, RAMModule{
			SizeGB: roundGB(sz),
			Type:   typ,
			MHz:    mhz,
			Vendor: MapVendor(kv["Manufacturer"]),
		})
	}
	return sanitizeModules(mods)
}

func splitDMIDevices(out string) []string {
	var blocks []string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			blocks = append(blocks, strings.Join(cur, "\n"))
			cur = nil
		}
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "Memory Device" {
			flush()
			cur = []string{line}
			continue
		}
		if cur != nil {
			cur = append(cur, line)
		}
	}
	flush()
	return blocks
}

func parseCapacity(s string) float64 {
	s = strings.TrimSpace(s)
	low := strings.ToLower(s)
	if s == "" || strings.Contains(low, "no module") || low == "unknown" || low == "not installed" {
		return 0
	}
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return 0
	}
	n, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || n <= 0 {
		return 0
	}
	unit := ""
	if len(fields) > 1 {
		unit = strings.ToLower(fields[1])
	}
	switch unit {
	case "tb", "tib":
		return n * 1024
	case "mb", "mib":
		return n / 1024
	case "kb", "kib":
		return n / (1024 * 1024)
	default:
		return n
	}
}

// ParseSpeed reads "4800 MT/s" or "3200 MHz".
func ParseSpeed(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	fields := strings.Fields(s)
	n, err := strconv.Atoi(strings.TrimRight(fields[0], ","))
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

// ClassifyDisk maps Windows MediaType and BusType (names or WMI numbers).
func ClassifyDisk(media, bus string, spindle int) string {
	media = strings.ToLower(strings.TrimSpace(media))
	bus = strings.ToLower(strings.TrimSpace(bus))
	if bus == "nvme" || bus == "17" {
		return "nvme"
	}
	if media == "hdd" || media == "3" || strings.Contains(media, "rotational") || spindle > 0 {
		return "hdd"
	}
	ssd := media == "ssd" || media == "4" || media == "scm" || media == "5" || strings.Contains(media, "solid")
	sata := bus == "sata" || bus == "11" || bus == "ata" || bus == "3"
	if ssd || sata {
		return "sata_ssd"
	}
	return ""
}

type winHWMem struct {
	Capacity float64 `json:"capacity"`
	SMBIOS   int     `json:"smbios"`
	MemType  int     `json:"memtype"`
	Cfg      int     `json:"cfg"`
	Speed    int     `json:"speed"`
	Vendor   string  `json:"vendor"`
}

type winHWDisk struct {
	Model   string  `json:"model"`
	Media   string  `json:"media"`
	Bus     string  `json:"bus"`
	Spindle float64 `json:"spindle"`
}

type winHWGPU struct {
	Name string  `json:"name"`
	RAM  float64 `json:"ram"`
}

type winHWJSON struct {
	Memory json.RawMessage `json:"memory"`
	Disk   json.RawMessage `json:"disk"`
	GPUs   json.RawMessage `json:"gpus"`
}

// ParseWindowsHW reads the JSON printed by the Windows hardware probe.
// Windows PowerShell writes a lone object when a list has one item.
func ParseWindowsHW(out string) (mods []RAMModule, diskModel, diskType string, gpus []AdapterMem) {
	raw := extractJSON(out)
	if raw == "" {
		return nil, "", "", nil
	}
	var p winHWJSON
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, "", "", nil
	}
	for _, m := range decodeWinList[winHWMem](p.Memory) {
		if m.Capacity <= 0 {
			continue
		}
		mods = append(mods, RAMModule{
			SizeGB: bytesToGB(uint64(m.Capacity)),
			Type:   MemoryKind(m.SMBIOS, m.MemType),
			MHz:    MemoryMHz(m.Cfg, m.Speed),
			Vendor: MapVendor(m.Vendor),
		})
	}
	mods = sanitizeModules(mods)
	if disks := decodeWinList[winHWDisk](p.Disk); len(disks) > 0 {
		diskModel = cleanText(disks[0].Model, 120)
		diskType = ClassifyDisk(disks[0].Media, disks[0].Bus, int(disks[0].Spindle))
	}
	for _, g := range decodeWinList[winHWGPU](p.GPUs) {
		gpus = append(gpus, AdapterMem{Name: g.Name, Bytes: ChooseAdapterBytes(0, uint64RAM(g.RAM))})
	}
	return mods, diskModel, diskType, gpus
}

func decodeWinList[T any](raw json.RawMessage) []T {
	raw = json.RawMessage(strings.TrimSpace(string(raw)))
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if raw[0] == '[' {
		var list []T
		if err := json.Unmarshal(raw, &list); err != nil {
			return nil
		}
		return list
	}
	var one T
	if err := json.Unmarshal(raw, &one); err != nil {
		return nil
	}
	return []T{one}
}

func uint64RAM(v float64) uint64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v < 0 {
		v += 4294967296
	}
	if v <= 0 || v >= (1<<53) {
		return 0
	}
	return uint64(v)
}

func extractJSON(s string) string {
	s = strings.TrimSpace(strings.TrimPrefix(s, "\uFEFF"))
	i := strings.IndexByte(s, '{')
	j := strings.LastIndexByte(s, '}')
	if i < 0 || j < i {
		return ""
	}
	return s[i : j+1]
}

// ChooseAdapterBytes prefers the registry QWORD. AdapterRAM is a 32-bit
// value and saturates near 4 GB, so those readings are ignored.
func ChooseAdapterBytes(registry, adapterRAM uint64) uint64 {
	if registry > 0 && registry < 64<<30 {
		return registry
	}
	if adapterRAM > 0 && adapterRAM < 0xFFF00000 {
		return adapterRAM
	}
	return 0
}

// MergeAdapterMemory joins registry rows with WMI AdapterRAM fallbacks.
func MergeAdapterMemory(reg, wmi []AdapterMem) []AdapterMem {
	out := make([]AdapterMem, 0, len(reg)+len(wmi))
	for _, a := range reg {
		a.Bytes = ChooseAdapterBytes(a.Bytes, 0)
		if cleanText(a.Name, 160) == "" {
			continue
		}
		out = append(out, a)
	}
	for _, w := range wmi {
		if cleanText(w.Name, 160) == "" {
			continue
		}
		found := false
		for i := range out {
			if sameAdapter(out[i].Name, w.Name) {
				if out[i].Bytes == 0 {
					out[i].Bytes = ChooseAdapterBytes(0, w.Bytes)
				}
				found = true
				break
			}
		}
		if !found {
			w.Bytes = ChooseAdapterBytes(0, w.Bytes)
			out = append(out, w)
		}
	}
	return out
}

func sameAdapter(a, b string) bool {
	a = strings.ToLower(strings.TrimSpace(a))
	b = strings.ToLower(strings.TrimSpace(b))
	if a == "" || b == "" {
		return false
	}
	return a == b || strings.Contains(a, b) || strings.Contains(b, a)
}

// IntegratedGPU reports a GPU that uses system RAM rather than its own.
func IntegratedGPU(name string) bool {
	if isVirtualGPU(name) || gpuRank(name) == 0 {
		return false
	}
	low := strings.ToLower(name)
	for _, n := range []string{
		"intel",
		"iris",
		"uhd",
		"hd graphics",
		"radeon graphics",
		"radeon(tm) graphics",
		"vega",
		"apple",
	} {
		if strings.Contains(low, n) {
			return true
		}
	}
	return radeonMobile.MatchString(low)
}

var radeonMobile = regexp.MustCompile(`radeon \d{3}m`)

// SharedGB is the largest integrated-GPU reservation, in gibibytes.
func SharedGB(adapters []AdapterMem) float64 {
	var best uint64
	for _, a := range adapters {
		name := cleanText(a.Name, 160)
		if name == "" || !IntegratedGPU(name) {
			continue
		}
		if a.Bytes > best {
			best = a.Bytes
		}
	}
	return bytesToGB(best)
}

// ParseSWVers reads `sw_vers`.
func ParseSWVers(out string) (product, version, build string) {
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		k, v, ok := splitKV(sc.Text())
		if !ok {
			continue
		}
		switch k {
		case "ProductName":
			product = v
		case "ProductVersion":
			version = v
		case "BuildVersion":
			build = v
		}
	}
	return product, version, build
}

// MacOSName is "macOS 15.2 Sequoia". Unknown majors stay without a marketing name.
func MacOSName(version string) string {
	version = strings.TrimSpace(version)
	head := version
	if i := strings.IndexByte(head, '.'); i >= 0 {
		head = head[:i]
	}
	major, _ := strconv.Atoi(head)
	name := "macOS"
	if version != "" {
		name += " " + version
	}
	if marketing, ok := macMarketing[major]; ok {
		name += " " + marketing
	}
	return cleanText(name, 80)
}

var macMarketing = map[int]string{
	11: "Big Sur",
	12: "Monterey",
	13: "Ventura",
	14: "Sonoma",
	15: "Sequoia",
	26: "Tahoe",
}

// MacDisk is one drive from system_profiler.
type MacDisk struct {
	Model string
	BSD   string
	Kind  string
}

// ParseMacProfile reads a combined system_profiler JSON document.
func ParseMacProfile(b []byte) (mods []RAMModule, disks []MacDisk) {
	var root map[string]any
	if err := json.Unmarshal(b, &root); err != nil {
		return nil, nil
	}
	if v, ok := root["SPMemoryDataType"]; ok {
		walkMemory(v, &mods)
	}
	if v, ok := root["SPNVMeDataType"]; ok {
		walkMacDisks(v, "nvme", &disks)
	}
	if v, ok := root["SPSerialATADataType"]; ok {
		walkMacDisks(v, "", &disks)
	}
	return sanitizeModules(mods), disks
}

func walkMemory(v any, out *[]RAMModule) {
	switch n := v.(type) {
	case []any:
		for _, item := range n {
			walkMemory(item, out)
		}
	case map[string]any:
		if child, ok := n["SPMemoryDataType"]; ok {
			before := len(*out)
			walkMemory(child, out)
			if len(*out) > before {
				return
			}
		}
		sz := parseCapacity(firstString(n, "dimm_size"))
		if sz <= 0 {
			// Apple Silicon reports the unified pool as a size string.
			sz = parseCapacity(firstString(n, "SPMemoryDataType"))
		}
		if sz <= 0 {
			return
		}
		typ := strings.TrimSpace(firstString(n, "dimm_type"))
		if strings.EqualFold(typ, "Unknown") {
			typ = ""
		}
		*out = append(*out, RAMModule{
			SizeGB: roundGB(sz),
			Type:   typ,
			MHz:    ParseSpeed(firstString(n, "dimm_speed")),
			Vendor: MapVendor(firstString(n, "dimm_manufacturer", "manufacturer")),
		})
	}
}

func walkMacDisks(v any, forced string, out *[]MacDisk) {
	switch n := v.(type) {
	case []any:
		for _, item := range n {
			walkMacDisks(item, forced, out)
		}
	case map[string]any:
		bsd := firstString(n, "bsd_name")
		if bsd != "" {
			model := firstString(n, "device_model", "_name")
			kind := forced
			if kind == "" {
				kind = macSATAKind(n)
			}
			*out = append(*out, MacDisk{Model: cleanText(model, 120), BSD: bsd, Kind: kind})
		}
		for _, key := range []string{"_items", "SPNVMeDataType", "SPSerialATADataType"} {
			if child, ok := n[key]; ok {
				walkMacDisks(child, forced, out)
			}
		}
	}
}

func macSATAKind(m map[string]any) string {
	med := strings.ToLower(firstString(m, "spsata_medium_type", "medium_type"))
	rot := strings.ToLower(firstString(m, "spsata_rotational_rate", "rotational_rate"))
	switch {
	case strings.Contains(med, "solid"):
		return "sata_ssd"
	case strings.Contains(med, "rotat") || strings.Contains(rot, "5400") || strings.Contains(rot, "7200") || strings.Contains(rot, "10000"):
		return "hdd"
	default:
		return ""
	}
}

// MatchMacDisk finds the drive behind a df device such as /dev/disk3s1s1.
// A single drive is used when the device name does not match.
func MatchMacDisk(disks []MacDisk, dev string) (model, kind string) {
	id := macDiskID(dev)
	for _, d := range disks {
		if id != "" && macDiskID(d.BSD) == id {
			return d.Model, d.Kind
		}
	}
	if len(disks) == 1 {
		return disks[0].Model, disks[0].Kind
	}
	return "", ""
}

func macDiskID(dev string) string {
	dev = strings.ToLower(dev)
	i := strings.Index(dev, "disk")
	if i < 0 {
		return ""
	}
	dev = dev[i:]
	j := len("disk")
	for j < len(dev) && dev[j] >= '0' && dev[j] <= '9' {
		j++
	}
	if j == len("disk") {
		return ""
	}
	return dev[:j]
}

// FormatModules renders "2 × 16 ГБ DDR5-4800". gb is the localized unit.
func FormatModules(mods []RAMModule, gb string) string {
	if len(mods) == 0 || gb == "" {
		return ""
	}
	type group struct {
		count int
		size  float64
		typ   string
		mhz   int
	}
	var groups []group
	for _, m := range mods {
		found := -1
		for i := range groups {
			if groups[i].size == m.SizeGB && groups[i].typ == m.Type && groups[i].mhz == m.MHz {
				found = i
				break
			}
		}
		if found >= 0 {
			groups[found].count++
			continue
		}
		groups = append(groups, group{count: 1, size: m.SizeGB, typ: m.Type, mhz: m.MHz})
	}
	part := func(count int, size float64, typ string, mhz int) string {
		s := formatGB(size, gb)
		if count > 1 {
			s = strconv.Itoa(count) + " × " + s
		}
		if typ != "" {
			s += " " + typ
		}
		if mhz > 0 {
			s += "-" + strconv.Itoa(mhz)
		}
		return s
	}
	if len(groups) == 1 {
		g := groups[0]
		return part(g.count, g.size, g.typ, g.mhz)
	}
	parts := make([]string, 0, len(mods))
	for _, m := range mods {
		parts = append(parts, part(1, m.SizeGB, m.Type, m.MHz))
	}
	return strings.Join(parts, " + ")
}

func formatGB(v float64, gb string) string {
	if math.Abs(v-math.Round(v)) < 0.05 {
		return strconv.Itoa(int(math.Round(v))) + " " + gb
	}
	return strconv.FormatFloat(v, 'f', 1, 64) + " " + gb
}

// CleanMountSource drops a findmnt bind suffix: /dev/nvme0n1p2[/home].
func CleanMountSource(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '['); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

// ParseDFDevice returns the filesystem column of the last df -P line.
func ParseDFDevice(out string) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) == 0 {
		return ""
	}
	fields := strings.Fields(lines[len(lines)-1])
	if len(fields) == 0 || fields[0] == "Filesystem" {
		return ""
	}
	return fields[0]
}
