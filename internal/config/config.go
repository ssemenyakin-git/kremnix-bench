// Package config remembers the few choices the window must keep.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// File is the on-disk document. New fields should stay optional.
type File struct {
	SkipSubmit bool `json:"skip_submit"`
}

var userConfigDir = os.UserConfigDir

// Path is kremnix-bench/config.json inside the user config directory.
func Path() (string, error) {
	dir, err := userConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "kremnix-bench", "config.json"), nil
}

// Load returns a zero file when nothing has been saved yet or the
// document cannot be read. The window then keeps the default: send.
func Load() File {
	path, err := Path()
	if err != nil {
		return File{}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return File{}
	}
	var f File
	if json.Unmarshal(b, &f) != nil {
		return File{}
	}
	return f
}

// Save writes the document, creating the directory when needed.
func Save(f File) error {
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o600)
}
