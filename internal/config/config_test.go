package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSave(t *testing.T) {
	dir := t.TempDir()
	prev := userConfigDir
	userConfigDir = func() (string, error) { return dir, nil }
	t.Cleanup(func() { userConfigDir = prev })

	if Load().SkipSubmit {
		t.Fatal("missing file defaults to send")
	}
	if err := Save(File{SkipSubmit: true}); err != nil {
		t.Fatal(err)
	}
	if !Load().SkipSubmit {
		t.Fatal("not saved")
	}
	path, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != filepath.Join(dir, "kremnix-bench") {
		t.Fatal(path)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", info.Mode().Perm())
	}
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if Load().SkipSubmit {
		t.Fatal("broken file must not flip the checkbox")
	}
}
