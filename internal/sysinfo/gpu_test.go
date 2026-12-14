package sysinfo

import "testing"

func TestSelectGPUsDropsVirtualAndOrdersDiscrete(t *testing.T) {
	raw := []string{
		"Microsoft Hyper-V Video",
		"Intel(R) UHD Graphics",
		"NVIDIA GeForce RTX 4070",
		"Microsoft Basic Display Adapter",
		"VMware SVGA 3D",
		"Red Hat Virtio GPU",
		"llvmpipe (LLVM 15)",
		"Parallels Display Adapter (WDDM)",
		"VirtualBox Graphics Adapter",
		"QXL paravirtual graphic card",
		"Microsoft Basic Render Driver",
		"Microsoft Remote Display Adapter",
	}
	got := SelectGPUs(raw)
	if len(got) != 2 {
		t.Fatalf("%v", got)
	}
	if got[0] != "NVIDIA GeForce RTX 4070" || got[1] != "Intel(R) UHD Graphics" {
		t.Fatalf("%v", got)
	}
	if JoinGPUs(got) != "NVIDIA GeForce RTX 4070 + Intel(R) UHD Graphics" {
		t.Fatal(JoinGPUs(got))
	}
}

func TestSelectGPUsRadeonDiscreteBeforeIntegrated(t *testing.T) {
	got := SelectGPUs([]string{
		"AMD Radeon 780M Graphics",
		"AMD Radeon RX 6800",
		"AMD Radeon 780M Graphics",
	})
	if len(got) != 2 || got[0] != "AMD Radeon RX 6800" || got[1] != "AMD Radeon 780M Graphics" {
		t.Fatalf("%v", got)
	}
}

func TestSelectGPUsEmptyWhenOnlyVirtual(t *testing.T) {
	if got := SelectGPUs([]string{"Microsoft Hyper-V Video", "  "}); len(got) != 0 {
		t.Fatalf("%v", got)
	}
}

func TestMachineVirtual(t *testing.T) {
	cases := []struct {
		mfg, model string
		hyp        bool
		want       bool
	}{
		{"Dell Inc.", "XPS 15", true, false},
		{"Dell Inc.", "XPS 15", false, false},
		{"Microsoft Corporation", "Virtual Machine", true, true},
		{"Microsoft Corporation", "Virtual Machine", false, true},
		{"VMware, Inc.", "VMware Virtual Platform", false, true},
		{"innotek GmbH", "VirtualBox", false, true},
		{"QEMU", "Standard PC (Q35 + ICH9, 2009)", false, true},
		{"Red Hat", "KVM", false, true},
		{"Xen", "HVM domU", false, true},
		{"Microsoft Corporation", "Surface Laptop", true, false},
	}
	for _, tc := range cases {
		if got := MachineVirtual(tc.mfg, tc.model, tc.hyp); got != tc.want {
			t.Errorf("%q / %q hyp=%v got %v", tc.mfg, tc.model, tc.hyp, got)
		}
	}
}

func TestOnBatteryPMSet(t *testing.T) {
	ac := "Now drawing from 'AC Power'\n -InternalBattery-0 (id=1)\t100%; charged; 0:00 remaining"
	if OnBatteryPMSet(ac) {
		t.Fatal("ac")
	}
	batt := "Now drawing from 'Battery Power'\n -InternalBattery-0\t80%; discharging; 2:10 remaining"
	if !OnBatteryPMSet(batt) {
		t.Fatal("battery")
	}
	if OnBatteryPMSet("No batteries") {
		t.Fatal("desktop")
	}
}

func TestMainsOnBattery(t *testing.T) {
	if MainsOnBattery(nil) {
		t.Fatal("no supply")
	}
	if MainsOnBattery([]string{"1"}) {
		t.Fatal("online")
	}
	if !MainsOnBattery([]string{"0"}) {
		t.Fatal("offline")
	}
	if MainsOnBattery([]string{"0", "1"}) {
		t.Fatal("one online")
	}
}

func TestDetectVirtOutput(t *testing.T) {
	if vm, known := DetectVirtOutput("none\n"); vm || !known {
		t.Fatal("none")
	}
	if vm, known := DetectVirtOutput("kvm"); !vm || !known {
		t.Fatal("kvm")
	}
	if vm, known := DetectVirtOutput(""); vm || known {
		t.Fatal("empty")
	}
	if vm, _ := DetectVirtOutput("microsoft"); !vm {
		t.Fatal("wsl")
	}
}

func TestParseWinProbe(t *testing.T) {
	out := "GPU|NVIDIA GeForce RTX 4070\r\nGPU|Intel(R) UHD Graphics\r\nMFG|Dell Inc.\r\nMDL|XPS 15\r\nHYP|True\r\n"
	gpus, mfg, model, hyp := ParseWinProbe(out)
	if len(gpus) != 2 || gpus[0] != "NVIDIA GeForce RTX 4070" || mfg != "Dell Inc." || model != "XPS 15" || !hyp {
		t.Fatalf("%v %q %q %v", gpus, mfg, model, hyp)
	}
	if MachineVirtual(mfg, model, hyp) {
		t.Fatal("physical machine with hypervisor present")
	}
}

func TestDecodeCmdOutUTF16(t *testing.T) {
	raw := []byte{'G', 0, 'P', 0, 'U', 0, '|', 0, 'A', 0, 'r', 0, 'c', 0}
	if got := DecodeCmdOut(raw); got != "GPU|Arc" {
		t.Fatalf("%q", got)
	}
	plain := DecodeCmdOut([]byte("GPU|Arc"))
	if plain != "GPU|Arc" {
		t.Fatalf("%q", plain)
	}
}
