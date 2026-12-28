package submit

import (
	"strings"
	"testing"

	"github.com/ssemenyakin-git/kremnix-bench/internal/sysinfo"
)

func sample() Payload {
	read := int64(3500)
	write := int64(2800)
	rand4k := int64(42000)
	return New(Input{
		AppVersion:   "0.1.0",
		OS:           "Linux",
		Arch:         "x86_64",
		RAMGB:        32,
		Threads:      16,
		GPURenderer:  "Radeon 780M",
		CPUBrand:     "AMD Ryzen 7 8745HS",
		ST:           47722,
		MT:           7246800,
		Mem:          20000,
		DiskSeqRead:  &read,
		DiskSeqWrite: &write,
		DiskRand4k:   &rand4k,
	})
}

func TestMarshalContract(t *testing.T) {
	got, err := Marshal(sample())
	if err != nil {
		t.Fatal(err)
	}
	want := `{"source":"app","test_version":1,"app_version":"0.1.0","os":"Linux","arch":"x86_64","ram_gb":32,"threads":16,"browser":"","gpu_renderer":"Radeon 780M","on_battery":false,"is_vm":false,"ram_modules":[],"cpu_slug":"","cpu_brand":"AMD Ryzen 7 8745HS","cpu_confirmed":true,"ai_model":"","raw":{"st":47722,"mt":7246800,"mem":20000,"disk_seq_read":3500,"disk_seq_write":2800,"disk_rand4k":42000}}`
	if string(got) != want {
		t.Fatalf("got %s", got)
	}
	if err := Validate(sample()); err != nil {
		t.Fatal(err)
	}
}

func TestOmitOptionalScores(t *testing.T) {
	p := sample()
	p.Raw.DiskSeqRead = nil
	p.Raw.DiskSeqWrite = nil
	p.Raw.DiskRand4k = nil
	got, err := Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	s := string(got)
	for _, key := range []string{`"disk_seq_read"`, `"disk_seq_write"`, `"disk_rand4k"`, `"gpu"`, `"ai_pp"`, `"ai_tg"`} {
		if strings.Contains(s, key) {
			t.Fatalf("key %s present in %s", key, s)
		}
	}
}

func TestNoHTMLEscape(t *testing.T) {
	p := sample()
	p.CPUBrand = "A<B&C"
	p.CPUConfirmed = true
	b, err := Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "A<B&C") {
		t.Fatal(string(b))
	}
}

func TestValidate(t *testing.T) {
	p := sample()
	p.Threads = 0
	if code := localCode(t, p); code != "threads" {
		t.Fatal(code)
	}
	p = sample()
	p.Raw.ST = 0
	if code := localCode(t, p); code != "st" {
		t.Fatal(code)
	}
	p = sample()
	p.Raw.MT = 0
	if code := localCode(t, p); code != "mt" {
		t.Fatal(code)
	}
	p = sample()
	p.Raw.Mem = 0
	if code := localCode(t, p); code != "mem" {
		t.Fatal(code)
	}
	p = sample()
	z := int64(0)
	p.Raw.DiskSeqRead = &z
	if code := localCode(t, p); code != "disk_seq_read" {
		t.Fatal(code)
	}
	p = sample()
	neg := -1.0
	p.Raw.GPU = &neg
	if code := localCode(t, p); code != "gpu" {
		t.Fatal(code)
	}
	p = sample()
	p.GPURenderer = strings.Repeat("я", 20000)
	if code := localCode(t, p); code != "size" {
		t.Fatal(code)
	}
	p = sample()
	p.TestVersion = 2
	if code := localCode(t, p); code != "version" {
		t.Fatal(code)
	}
	p = sample()
	p.Source = "nope"
	if code := localCode(t, p); code != "source" {
		t.Fatal(code)
	}
	p = sample()
	p.CPUBrand = ""
	p.CPUConfirmed = false
	if err := Validate(p); err != nil {
		t.Fatal(err)
	}
	b, _ := Marshal(p)
	if !strings.Contains(string(b), `"cpu_confirmed":false`) {
		t.Fatal(string(b))
	}
}

func localCode(t *testing.T, p Payload) string {
	t.Helper()
	err := Validate(p)
	le, ok := AsLocal(err)
	if !ok {
		t.Fatalf("got %v", err)
	}
	return le.Code
}

func TestCPUCatalogURL(t *testing.T) {
	u, ok := CPUCatalogURL("ryzen-7-8745hs")
	if !ok || u != "https://kremnix.com/cpu/ryzen-7-8745hs" {
		t.Fatal(u, ok)
	}
	if _, ok := CPUCatalogURL(""); ok {
		t.Fatal("empty slug")
	}
	if _, ok := CPUCatalogURL("bad/slug"); ok {
		t.Fatal("slash")
	}
}

func TestShareURL(t *testing.T) {
	u, ok := ShareURL("abc-1")
	if !ok || u != "https://kremnix.com/test#r=abc-1" {
		t.Fatal(u, ok)
	}
	if _, ok := ShareURL(""); ok {
		t.Fatal("empty")
	}
	if _, ok := ShareURL("not a uuid"); ok {
		t.Fatal("spaces")
	}
	if _, ok := ShareURL("javascript:alert(1)"); ok {
		t.Fatal("scheme")
	}
}

func TestNormalizeBrandBeforeSend(t *testing.T) {
	p := sample()
	p = New(Input{
		AppVersion:  "0.1.0",
		OS:          "Windows",
		Arch:        "x86_64",
		RAMGB:       32,
		Threads:     16,
		GPURenderer: "Radeon 780M",
		CPUBrand:    "AMD Ryzen 7 8745HS w/ Radeon 780M Graphics",
		ST:          1,
		MT:          1,
		Mem:         1,
	})
	if p.CPUBrand != "AMD Ryzen 7 8745HS" || !p.CPUConfirmed {
		t.Fatal(p.CPUBrand, p.CPUConfirmed)
	}
	p = New(Input{
		AppVersion: "0.1.0", OS: "Windows", Arch: "x86_64", RAMGB: 16, Threads: 16,
		CPUBrand: "Intel(R) Core(TM) Ultra 7 155H", ST: 1, MT: 1, Mem: 1,
	})
	if p.CPUBrand != "Intel Core Ultra 7 155H" {
		t.Fatal(p.CPUBrand)
	}
}

func TestOptionalMachineFields(t *testing.T) {
	body, err := Marshal(sample())
	if err != nil {
		t.Fatal(err)
	}
	s := string(body)
	for _, key := range []string{`"p_cores"`, `"e_cores"`, `"max_mhz"`} {
		if strings.Contains(s, key) {
			t.Fatalf("%s leaked into %s", key, s)
		}
	}
	in := Input{
		AppVersion: "0.1.0", OS: "Windows", Arch: "x86_64", RAMGB: 32, Threads: 16,
		CPUBrand: "AMD Ryzen 7 8745HS", ST: 1, MT: 1, Mem: 1,
		PCores: 8, ECores: 8, MaxMHz: 5100,
	}
	got, err := Marshal(New(in))
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	for _, part := range []string{`"p_cores":8`, `"e_cores":8`, `"max_mhz":5100`} {
		if !strings.Contains(text, part) {
			t.Fatalf("missing %s in %s", part, text)
		}
	}
	in.PCores = 0
	in.ECores = -1
	in.MaxMHz = 0
	got, err = Marshal(New(in))
	if err != nil {
		t.Fatal(err)
	}
	text = string(got)
	for _, key := range []string{`"p_cores"`, `"e_cores"`, `"max_mhz"`} {
		if strings.Contains(text, key) {
			t.Fatalf("%s present in %s", key, text)
		}
	}
}

func TestMachineFlagsAndGPUList(t *testing.T) {
	p := New(Input{
		AppVersion:  "0.3.0",
		OS:          "Windows",
		Arch:        "x86_64",
		RAMGB:       32,
		Threads:     16,
		GPURenderer: "NVIDIA GeForce RTX 4070",
		GPUList:     []string{"NVIDIA GeForce RTX 4070", "Intel UHD Graphics", " "},
		OnBattery:   true,
		IsVM:        true,
		CPUBrand:    "Intel Core Ultra 7 155H",
		ST:          1, MT: 1, Mem: 1,
	})
	b, err := Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, part := range []string{
		`"gpu_renderer":"NVIDIA GeForce RTX 4070"`,
		`"gpu_list":["NVIDIA GeForce RTX 4070","Intel UHD Graphics"]`,
		`"on_battery":true`,
		`"is_vm":true`,
	} {
		if !strings.Contains(s, part) {
			t.Fatalf("missing %s in %s", part, s)
		}
	}
	if err := Validate(p); err != nil {
		t.Fatal(err)
	}
}

func TestHardwareFields(t *testing.T) {
	p := New(Input{
		AppVersion:  "0.4.0",
		OS:          "Windows",
		Arch:        "x86_64",
		RAMGB:       32,
		Threads:     16,
		OSName:      "Windows 11 Pro",
		OSVersion:   "24H2 (26100.2605)",
		RAMType:     "DDR5",
		RAMMHz:      4800,
		GPUSharedGB: 16,
		DiskModel:   "Samsung SSD 980",
		DiskType:    "nvme",
		RAMModules: []sysinfo.RAMModule{
			{SizeGB: 16, Type: "DDR5", MHz: 4800, Vendor: "Samsung"},
			{SizeGB: 16, Type: "DDR5", MHz: 4800, Vendor: "Samsung"},
		},
		CPUBrand: "AMD Ryzen 7 8745HS",
		ST:       1, MT: 1, Mem: 1,
	})
	b, err := Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, part := range []string{
		`"os_name":"Windows 11 Pro"`,
		`"os_version":"24H2 (26100.2605)"`,
		`"ram_type":"DDR5"`,
		`"ram_mhz":4800`,
		`"gpu_shared_gb":16`,
		`"disk_model":"Samsung SSD 980"`,
		`"disk_type":"nvme"`,
		`"ram_modules":[{"size_gb":16,"type":"DDR5","mhz":4800,"vendor":"Samsung"},{"size_gb":16,"type":"DDR5","mhz":4800,"vendor":"Samsung"}]`,
	} {
		if !strings.Contains(s, part) {
			t.Fatalf("missing %s in %s", part, s)
		}
	}
	if err := Validate(p); err != nil {
		t.Fatal(err)
	}
	p = New(Input{
		AppVersion: "0.4.0", OS: "Linux", Arch: "x86_64", RAMGB: 16, Threads: 8,
		RAMMHz: 50, GPUSharedGB: 400, DiskType: "scsi",
		CPUBrand: "AMD Ryzen 7 8745HS", ST: 1, MT: 1, Mem: 1,
	})
	b, err = Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	s = string(b)
	for _, key := range []string{`"ram_mhz"`, `"gpu_shared_gb"`, `"disk_type"`, `"os_name"`} {
		if strings.Contains(s, key) {
			t.Fatalf("%s leaked into %s", key, s)
		}
	}
	if !strings.Contains(s, `"ram_modules":[]`) {
		t.Fatal(s)
	}
}

func TestDefaultAPI(t *testing.T) {
	if DefaultAPI != "https://kremnix.com/api/bench" {
		t.Fatal(DefaultAPI)
	}
	if TestVersion != 1 || SourceApp != "app" || MaxBody != 32*1024 {
		t.Fatal("constants")
	}
}
