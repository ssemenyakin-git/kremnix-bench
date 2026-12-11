package sysinfo

import "math"

// OSName maps a GOOS value to the string the API example uses.
func OSName(goos string) string {
	switch goos {
	case "windows":
		return "Windows"
	case "linux":
		return "Linux"
	case "darwin":
		return "macOS"
	default:
		if goos == "" {
			return "unknown"
		}
		return goos
	}
}

// ArchName maps a GOARCH value to a conventional name.
func ArchName(goarch string) string {
	switch goarch {
	case "amd64":
		return "x86_64"
	case "386":
		return "x86"
	case "arm64":
		return "arm64"
	case "arm":
		return "arm"
	default:
		if goarch == "" {
			return "unknown"
		}
		return goarch
	}
}

// RAMGB rounds a byte count to the nearest gibibyte. A non-zero amount
// below half a gibibyte is reported as 1. Zero stays zero.
func RAMGB(bytes uint64) int {
	if bytes == 0 {
		return 0
	}
	gb := float64(bytes) / (1024 * 1024 * 1024)
	n := int(math.Round(gb))
	if n < 1 {
		return 1
	}
	return n
}
