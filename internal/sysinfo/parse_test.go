package sysinfo

import "testing"

func TestParseCPUBrand(t *testing.T) {
	in := "processor\t: 0\nvendor_id\t: AuthenticAMD\nmodel name\t: AMD Ryzen 7 8745HS w/ Radeon 780M Graphics\nprocessor\t: 1\nmodel name\t: ignored\n"
	got := parseCPUBrand(in)
	want := "AMD Ryzen 7 8745HS w/ Radeon 780M Graphics"
	if got != want {
		t.Fatalf("got %q", got)
	}
}

func TestParseCPUBrandARM(t *testing.T) {
	in := "processor\t: 0\nmodel name\t: \nHardware\t: BCM2711\nModel\t: Raspberry Pi 4 Model B Rev 1.4\n"
	// empty model name is skipped; Hardware wins over Model
	if got := parseCPUBrand(in); got != "BCM2711" {
		t.Fatalf("got %q", got)
	}
	if got := parseCPUBrand("Model : Some Board\n"); got != "Some Board" {
		t.Fatalf("model got %q", got)
	}
}

func TestParseMemTotal(t *testing.T) {
	in := "MemFree:        1024 kB\nMemTotal:       32768000 kB\n"
	if got := parseMemTotal(in); got != 32768000*1024 {
		t.Fatalf("got %d", got)
	}
	if parseMemTotal("nope") != 0 {
		t.Fatal("expected 0")
	}
}

func TestParseLSPCI(t *testing.T) {
	in := "00:1f.0 \"ISA bridge\" \"Intel Corporation\" \"Device 5182\"\n" +
		"00:02.0 \"VGA compatible controller\" \"Intel Corporation\" \"Raptor Lake-P [Iris Xe Graphics]\" -r04 \"Intel Corporation\" \"Device 0000\"\n" +
		"01:00.0 \"3D controller\" \"NVIDIA Corporation\" \"GA107\"\n"
	got := parseLSPCI(in)
	if len(got) != 2 || got[0] != "Raptor Lake-P [Iris Xe Graphics]" || got[1] != "GA107" {
		t.Fatalf("%v", got)
	}
	if parseLSPCI("no quotes") != nil {
		t.Fatal("expected empty")
	}
}

func TestParseDisplaysJSON(t *testing.T) {
	raw := []byte(`{
	  "SPDisplaysDataType": [
	    {
	      "_name": "Apple M2",
	      "sppci_model": "Apple M2",
	      "spdisplays_ndrvs": [
	        {"_name": "Color LCD"}
	      ]
	    }
	  ]
	}`)
	got := parseDisplaysJSON(raw)
	if len(got) != 1 || got[0] != "Apple M2" {
		t.Fatalf("%v", got)
	}
	if parseDisplaysJSON([]byte("{")) != nil {
		t.Fatal("bad json")
	}
	fallback := []byte(`{"SPDisplaysDataType":[{"_name":"Intel Iris"},{"sppci_model":"Radeon Pro 5500M","_name":"display"}]}`)
	got = parseDisplaysJSON(fallback)
	if len(got) != 2 || got[0] != "Intel Iris" || got[1] != "Radeon Pro 5500M" {
		t.Fatalf("%v", got)
	}
}

func TestNamesAndRAM(t *testing.T) {
	if OSName("windows") != "Windows" || OSName("linux") != "Linux" || OSName("darwin") != "macOS" {
		t.Fatal("os")
	}
	if OSName("freebsd") != "freebsd" || OSName("") != "unknown" {
		t.Fatal("os fallback")
	}
	if ArchName("amd64") != "x86_64" || ArchName("arm64") != "arm64" || ArchName("386") != "x86" {
		t.Fatal("arch")
	}
	if RAMGB(0) != 0 || RAMGB(16<<30) != 16 || RAMGB(1) != 1 {
		t.Fatal("ram")
	}
	// 15.6 GiB rounds to 16.
	gb := 15.6 * float64(1024*1024*1024)
	if RAMGB(uint64(gb)) != 16 {
		t.Fatal("round")
	}
}

func TestCleanText(t *testing.T) {
	if got := cleanText("  AMD   Ryzen \n 7 ", 200); got != "AMD Ryzen 7" {
		t.Fatalf("got %q", got)
	}
	long := cleanText("абвгд", 4) // 2-byte runes; cut must stay valid UTF-8
	if long == "" {
		t.Fatal("empty")
	}
}

func TestCollectSmoke(t *testing.T) {
	info := Collect()
	if info.Threads < 1 || info.Threads > 512 {
		t.Fatal(info.Threads)
	}
	if info.OS == "" || info.Arch == "" {
		t.Fatalf("%+v", info)
	}
}
