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
	if !strings.Contains(out.String(), "kremnix-bench 0.1.0") {
		t.Fatal(out.String())
	}

	out.Reset()
	if code := run([]string{"-h"}, strings.NewReader(""), &out, io.Discard); code != 0 {
		t.Fatal(code)
	}
	if !strings.Contains(out.String(), "-dry-run") || !strings.Contains(out.String(), "Использование") {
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

func TestIsTerminal(t *testing.T) {
	if isTerminal(strings.NewReader("")) {
		t.Fatal("reader is not a terminal")
	}
}
