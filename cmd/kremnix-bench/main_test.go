package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestVersionAndHelp(t *testing.T) {
	var out bytes.Buffer
	if code := run([]string{"-version"}, strings.NewReader(""), &out, io.Discard); code != 0 {
		t.Fatal(code)
	}
	if !strings.Contains(out.String(), "kremnix-bench 0.2.1") {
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
	if !strings.Contains(out.String(), "0.2.1") {
		t.Fatal(out.String())
	}
}

func TestIsTerminal(t *testing.T) {
	if isTerminal(strings.NewReader("")) {
		t.Fatal("reader is not a terminal")
	}
}
