package sysinfo

import "testing"

func TestMemoryKind(t *testing.T) {
	cases := []struct {
		smbios, mem int
		want        string
	}{
		{26, 0, "DDR4"},
		{34, 24, "DDR5"},
		{35, 0, "LPDDR5"},
		{30, 0, "LPDDR4"},
		{24, 0, "DDR3"},
		{29, 0, "LPDDR3"},
		{0, 26, "DDR4"},
		{2, 24, "DDR3"},
		{1, 0, ""},
		{99, 7, ""},
	}
	for _, c := range cases {
		if got := MemoryKind(c.smbios, c.mem); got != c.want {
			t.Fatalf("MemoryKind(%d,%d)=%q want %q", c.smbios, c.mem, got, c.want)
		}
	}
	if MemoryMHz(0, 3200) != 3200 || MemoryMHz(4800, 5600) != 4800 || MemoryMHz(0, 0) != 0 {
		t.Fatal("MemoryMHz")
	}
}

func TestFormatWindowsOS(t *testing.T) {
	name, ver := FormatWindowsOS("Windows 10 Pro", "24H2", "26100", "2605")
	if name != "Windows 11 Pro" || ver != "24H2 (26100.2605)" {
		t.Fatalf("got %q %q", name, ver)
	}
	name, ver = FormatWindowsOS("Windows 10 Home", "22H2", "19045", "5247")
	if name != "Windows 10 Home" || ver != "22H2 (19045.5247)" {
		t.Fatalf("win10 got %q %q", name, ver)
	}
	name, _ = FormatWindowsOS("Windows 10 Pro for Workstations", "", "22000", "1")
	if name != "Windows 11 Pro for Workstations" {
		t.Fatal(name)
	}
	name, _ = FormatWindowsOS("Windows 11 Pro", "24H2", "26100", "1")
	if name != "Windows 11 Pro" {
		t.Fatal(name)
	}
	_, ver = FormatWindowsOS("Windows 10 Pro", "", "26100", "2605")
	if ver != "26100.2605" {
		t.Fatal(ver)
	}
}

func TestMapVendor(t *testing.T) {
	if got := MapVendor("  Samsung  "); got != "Samsung" {
		t.Fatal(got)
	}
	if got := MapVendor("80CE"); got != "Samsung" {
		t.Fatal(got)
	}
	if got := MapVendor("80CE000000000000"); got != "Samsung" {
		t.Fatal(got)
	}
	if got := MapVendor("802C"); got != "Micron" {
		t.Fatal(got)
	}
	if got := MapVendor("80AD"); got != "SK Hynix" {
		t.Fatal(got)
	}
	if got := MapVendor("Bank 1, Hex 0xCE"); got != "Samsung" {
		t.Fatal(got)
	}
	if got := MapVendor("Unknown"); got != "" {
		t.Fatal(got)
	}
	if got := MapVendor("80FF"); got != "80FF" {
		t.Fatal(got)
	}
	if got := MapVendor("G.Skill"); got != "G.Skill" {
		t.Fatal(got)
	}
}

func TestParseOSRelease(t *testing.T) {
	in := "# comment\nNAME=\"Ubuntu\"\nPRETTY_NAME=\"Ubuntu 24.04.1 LTS\"\nVERSION_ID=\"24.04\"\n"
	if got := ParseOSRelease(in); got != "Ubuntu 24.04.1 LTS" {
		t.Fatalf("got %q", got)
	}
	in = "PRETTY_NAME=\"A \\\"quoted\\\" name\"\n"
	if got := ParseOSRelease(in); got != `A "quoted" name` {
		t.Fatalf("got %q", got)
	}
	if ParseOSRelease("NAME=Ubuntu\n") != "" {
		t.Fatal("missing pretty name")
	}
}

func TestParseLSBLK(t *testing.T) {
	in := `NAME="nvme0n1" MODEL="Samsung SSD 980 PRO" ROTA="0" TRAN="nvme"
NAME="sda" MODEL="ST1000DM010-2EP102" ROTA="1" TRAN="sata"
NAME="sdb" MODEL="Samsung SSD 870" ROTA="0" TRAN="sata"
`
	devs := ParseLSBLK(in)
	if len(devs) != 3 {
		t.Fatal(len(devs))
	}
	model, kind := PickBlock(devs, "/dev/nvme0n1p2", "")
	if model != "Samsung SSD 980 PRO" || kind != "nvme" {
		t.Fatalf("nvme %q %q", model, kind)
	}
	model, kind = PickBlock(devs, "/dev/sda1", "")
	if kind != "hdd" || model != "ST1000DM010-2EP102" {
		t.Fatalf("hdd %q %q", model, kind)
	}
	_, kind = PickBlock(devs, "/dev/sdb", "")
	if kind != "sata_ssd" {
		t.Fatal(kind)
	}
	model, kind = PickBlock(devs, "/dev/mapper/vg-root", "nvme0n1")
	if kind != "nvme" || model == "" {
		t.Fatalf("lvm %q %q", model, kind)
	}
	if DeviceHolds("nvme0n1", "nvme0n10") {
		t.Fatal("nvme0n1 must not own nvme0n10")
	}
	if DeviceHolds("sda", "sdb1") {
		t.Fatal("sda/sdb")
	}
	if ParseDiskAncestor("vg-root lvm\nnvme0n1p3 part\nnvme0n1 disk\n") != "nvme0n1" {
		t.Fatal("ancestor")
	}
	if ClassifyBlock("nvme", "1") != "nvme" || ClassifyBlock("sata", "1") != "hdd" || ClassifyBlock("usb", "0") != "sata_ssd" {
		t.Fatal("classify block")
	}
}

func TestParseDMIMemory(t *testing.T) {
	in := `
Handle 0x0001, DMI type 17, 92 bytes
Memory Device
	Size: No Module Installed
	Type: Unknown

Handle 0x0002, DMI type 17, 92 bytes
Memory Device
	Size: 16 GB
	Type: DDR5
	Speed: 5600 MT/s
	Manufacturer: 80CE
	Configured Memory Speed: 4800 MT/s

Handle 0x0003, DMI type 17, 92 bytes
Memory Device
	Size: 16384 MB
	Type: DDR5
	Speed: 4800 MT/s
	Manufacturer: Samsung
	Configured Memory Speed: 4800 MT/s
`
	mods := ParseDMIMemory(in)
	if len(mods) != 2 {
		t.Fatal(len(mods), mods)
	}
	if mods[0].SizeGB != 16 || mods[0].Type != "DDR5" || mods[0].MHz != 4800 || mods[0].Vendor != "Samsung" {
		t.Fatalf("%+v", mods[0])
	}
	if mods[1].SizeGB != 16 || mods[1].Vendor != "Samsung" {
		t.Fatalf("%+v", mods[1])
	}
	line := FormatModules(mods, "ГБ")
	if line != "2 × 16 ГБ DDR5-4800" {
		t.Fatal(line)
	}
}

func TestParseWindowsHW(t *testing.T) {
	in := `noise
{"memory":[{"capacity":17179869184,"smbios":34,"memtype":0,"cfg":4800,"speed":5600,"vendor":"Samsung"},{"capacity":17179869184,"smbios":34,"memtype":0,"cfg":4800,"speed":5600,"vendor":"80CE"}],"gpus":[{"name":"Intel UHD Graphics","ram":4294967295},{"name":"NVIDIA GeForce RTX 4070","ram":8589934592}],"disk":{"model":"Samsung SSD 980","media":"SSD","bus":"NVMe","spindle":0}}`
	mods, model, kind, gpus := ParseWindowsHW(in)
	if len(mods) != 2 || mods[0].Type != "DDR5" || mods[0].MHz != 4800 || mods[0].SizeGB != 16 {
		t.Fatalf("%+v", mods)
	}
	if model != "Samsung SSD 980" || kind != "nvme" {
		t.Fatalf("disk %q %q", model, kind)
	}
	merged := MergeAdapterMemory([]AdapterMem{{
		Name:  "Intel(R) UHD Graphics",
		Bytes: 16 << 30,
	}}, gpus)
	if got := SharedGB(merged); got != 16 {
		t.Fatalf("shared %v", got)
	}
	if SharedGB(gpus) != 0 {
		t.Fatal("capped AdapterRAM must not count")
	}
	one := `{"memory":{"capacity":17179869184,"smbios":26,"memtype":0,"cfg":3200,"speed":3200,"vendor":"Kingston"},"gpus":{"name":"Intel UHD Graphics","ram":2147483648},"disk":{"model":"WDC WD10","media":"HDD","bus":"SATA","spindle":7200}}`
	mods, model, kind, gpus = ParseWindowsHW(one)
	if len(mods) != 1 || mods[0].Type != "DDR4" || mods[0].Vendor != "Kingston" {
		t.Fatalf("single %+v", mods)
	}
	if model != "WDC WD10" || kind != "hdd" {
		t.Fatalf("single disk %q %q", model, kind)
	}
	if SharedGB(gpus) != 2 {
		t.Fatalf("small adapter %v", SharedGB(gpus))
	}
	if !IntegratedGPU("AMD Radeon(TM) Graphics") || !IntegratedGPU("Radeon 780M Graphics") {
		t.Fatal("igpu")
	}
	if IntegratedGPU("NVIDIA GeForce RTX 4070") || IntegratedGPU("AMD Radeon RX 6800") {
		t.Fatal("discrete")
	}
}

func TestClassifyDisk(t *testing.T) {
	if ClassifyDisk("HDD", "SATA", 7200) != "hdd" {
		t.Fatal("hdd")
	}
	if ClassifyDisk("SSD", "SATA", 0) != "sata_ssd" {
		t.Fatal("sata")
	}
	if ClassifyDisk("Unspecified", "NVMe", 0) != "nvme" {
		t.Fatal("nvme")
	}
	if ClassifyDisk("4", "17", 0) != "nvme" {
		t.Fatal("wmi nvme")
	}
	if ClassifyDisk("3", "11", 0) != "hdd" {
		t.Fatal("wmi hdd")
	}
	if ClassifyDisk("", "RAID", 0) != "" {
		t.Fatal("unknown raid")
	}
}

func TestMacOSProfile(t *testing.T) {
	if got := MacOSName("15.2"); got != "macOS 15.2 Sequoia" {
		t.Fatal(got)
	}
	if got := MacOSName("26.1"); got != "macOS 26.1 Tahoe" {
		t.Fatal(got)
	}
	if got := MacOSName("13.6.7"); got != "macOS 13.6.7 Ventura" {
		t.Fatal(got)
	}
	if got := MacOSName("10.15.7"); got != "macOS 10.15.7" {
		t.Fatal(got)
	}
	_, ver, build := ParseSWVers("ProductName:\tmacOS\nProductVersion:\t15.2\nBuildVersion:\t24C101\n")
	if ver != "15.2" || build != "24C101" {
		t.Fatal(ver, build)
	}
	raw := []byte(`{
	  "SPMemoryDataType": [{
	    "_name": "Memory",
	    "dimm_type": "LPDDR5",
	    "SPMemoryDataType": [{
	      "_name": "SPMemory",
	      "dimm_size": "16 GB",
	      "dimm_type": "LPDDR5",
	      "dimm_speed": "6400 MHz"
	    }]
	  }],
	  "SPNVMeDataType": [{
	    "_name": "Apple SSD Controller",
	    "_items": [{
	      "_name": "APPLE SSD AP0512Z",
	      "bsd_name": "disk0",
	      "device_model": "APPLE SSD AP0512Z"
	    }]
	  }],
	  "SPSerialATADataType": [{
	    "_items": [{
	      "_name": "ST1000",
	      "bsd_name": "disk2",
	      "device_model": "ST1000DM003",
	      "spsata_medium_type": "Rotational",
	      "spsata_rotational_rate": "7200"
	    }]
	  }]
	}`)
	mods, disks := ParseMacProfile(raw)
	if len(mods) != 1 || mods[0].SizeGB != 16 || mods[0].Type != "LPDDR5" || mods[0].MHz != 6400 {
		t.Fatalf("mem %+v", mods)
	}
	model, kind := MatchMacDisk(disks, "/dev/disk3s1s1")
	if model != "" || kind != "" {
		t.Fatalf("unmatched should be empty when several disks exist, got %q %q", model, kind)
	}
	model, kind = MatchMacDisk(disks, "/dev/disk0s1")
	if model != "APPLE SSD AP0512Z" || kind != "nvme" {
		t.Fatalf("nvme %q %q", model, kind)
	}
	model, kind = MatchMacDisk(disks, "disk2s1")
	if kind != "hdd" || model != "ST1000DM003" {
		t.Fatalf("hdd %q %q", model, kind)
	}
	intel := []byte(`{"SPMemoryDataType":[
	  {"_name":"BANK 0","dimm_size":"8 GB","dimm_type":"DDR4","dimm_speed":"2667 MHz","dimm_manufacturer":"Micron"},
	  {"_name":"BANK 1","dimm_size":"8 GB","dimm_type":"DDR4","dimm_speed":"2667 MHz","dimm_manufacturer":"802C"}
	]}`)
	mods, _ = ParseMacProfile(intel)
	if len(mods) != 2 || mods[1].Vendor != "Micron" {
		t.Fatalf("intel %+v", mods)
	}
	if FormatModules(mods, "GB") != "2 × 8 GB DDR4-2667" {
		t.Fatal(FormatModules(mods, "GB"))
	}
	apple := []byte(`{"SPMemoryDataType":[{"dimm_type":"LPDDR5","dimm_manufacturer":"Apple","SPMemoryDataType":"16 GB"}]}`)
	mods, _ = ParseMacProfile(apple)
	if len(mods) != 1 || mods[0].SizeGB != 16 || mods[0].Type != "LPDDR5" || mods[0].Vendor != "Apple" {
		t.Fatalf("apple %+v", mods)
	}
	model, kind = MatchMacDisk([]MacDisk{{Model: "APPLE SSD", BSD: "disk0"}}, "/dev/disk0s1")
	if model != "APPLE SSD" || kind != "" {
		t.Fatalf("model only %q %q", model, kind)
	}
}

func TestChooseAdapterBytes(t *testing.T) {
	if ChooseAdapterBytes(16<<30, 0xFFFFFFFF) != 16<<30 {
		t.Fatal("registry")
	}
	if ChooseAdapterBytes(0, 2<<30) != 2<<30 {
		t.Fatal("small adapter ram")
	}
	if ChooseAdapterBytes(0, 0xFFFFFFFF) != 0 {
		t.Fatal("cap")
	}
}

func TestMountHelpers(t *testing.T) {
	if CleanMountSource("/dev/nvme0n1p2[/home]") != "/dev/nvme0n1p2" {
		t.Fatal("mount")
	}
	df := "Filesystem 1024-blocks Used Available Capacity Mounted on\n/dev/nvme0n1p2 100 1 99 1% /\n"
	if ParseDFDevice(df) != "/dev/nvme0n1p2" {
		t.Fatal(ParseDFDevice(df))
	}
}
