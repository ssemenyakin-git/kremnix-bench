package main

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/ssemenyakin-git/kremnix-bench/internal/bench"
	"github.com/ssemenyakin-git/kremnix-bench/internal/sysinfo"
)

func TestVersionAndHelp(t *testing.T) {
	var out bytes.Buffer
	if code := run([]string{"-version"}, strings.NewReader(""), &out, io.Discard); code != 0 {
		t.Fatal(code)
	}
	if !strings.Contains(out.String(), "kremnix-bench 0.4.0") {
		t.Fatal(out.String())
	}

	out.Reset()
	if code := run([]string{"-h"}, strings.NewReader(""), &out, io.Discard); code != 0 {
		t.Fatal(code)
	}
	if !strings.Contains(out.String(), "-dry-run") || !strings.Contains(out.String(), "Использование") || !strings.Contains(out.String(), "--cli") {
		t.Fatal(out.String())
	}

	out.Reset()
	if code := run([]string{"-lang", "en", "-h"}, strings.NewReader(""), &out, io.Discard); code != 0 {
		t.Fatal(code)
	}
	if !strings.Contains(out.String(), "Usage:") {
		t.Fatal(out.String())
	}
}

func TestBadFlags(t *testing.T) {
	var errb bytes.Buffer
	if code := run([]string{"-api", "ftp://example.com"}, strings.NewReader(""), io.Discard, &errb); code != 2 {
		t.Fatal(code, errb.String())
	}
	errb.Reset()
	if code := run([]string{"-nope"}, strings.NewReader(""), io.Discard, &errb); code != 2 {
		t.Fatal(code, errb.String())
	}
	errb.Reset()
	if code := run([]string{"extra"}, strings.NewReader(""), io.Discard, &errb); code != 2 {
		t.Fatal(code, errb.String())
	}
}

func TestWantCLI(t *testing.T) {
	if wantCLI(nil) || wantCLI([]string{"-psn_0_123"}) {
		t.Fatal("gui launch")
	}
	if !wantCLI([]string{"--cli"}) || !wantCLI([]string{"-dry-run"}) || !wantCLI([]string{"extra"}) {
		t.Fatal("cli launch")
	}
}

func TestCLIFlagAccepted(t *testing.T) {
	var out bytes.Buffer
	if code := run([]string{"--cli", "-version"}, strings.NewReader(""), &out, io.Discard); code != 0 {
		t.Fatal(code, out.String())
	}
	if !strings.Contains(out.String(), "0.4.0") {
		t.Fatal(out.String())
	}
}

func TestBuildPayloadMachine(t *testing.T) {
	p := buildPayload(sysinfo.Info{
		CPUBrand:  "AMD Ryzen 7 8745HS",
		Threads:   8,
		RAMGB:     16,
		OS:        "Windows",
		Arch:      "x86_64",
		GPUs:      []string{"NVIDIA GeForce RTX 4070", "Intel UHD Graphics"},
		OnBattery: true,
		IsVM:      true,
	}, bench.Result{ST: 10, MT: 20, Mem: 45000})
	if p.GPURenderer != "NVIDIA GeForce RTX 4070" {
		t.Fatal(p.GPURenderer)
	}
	if len(p.GPUList) != 2 || p.GPUList[1] != "Intel UHD Graphics" {
		t.Fatal(p.GPUList)
	}
	if !p.OnBattery || !p.IsVM {
		t.Fatalf("battery %v vm %v", p.OnBattery, p.IsVM)
	}
}

func TestIsTerminal(t *testing.T) {
	if isTerminal(strings.NewReader("")) {
		t.Fatal("reader is not a terminal")
	}
}
