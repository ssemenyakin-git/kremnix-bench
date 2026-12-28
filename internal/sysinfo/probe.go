package sysinfo

import (
	"context"
	"time"
)

const probeTimeout = 3 * time.Second

func runProbe(name string, args ...string) ([]byte, error) {
	return runFor(probeTimeout, name, args...)
}

func runFor(d time.Duration, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), d)
	defer cancel()
	return hiddenOutput(ctx, name, args...)
}
