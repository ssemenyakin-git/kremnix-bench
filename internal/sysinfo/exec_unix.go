//go:build !windows

package sysinfo

import (
	"context"
	"os/exec"
)

func hiddenOutput(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	return cmd.Output()
}
