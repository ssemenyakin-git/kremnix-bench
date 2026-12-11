package sysinfo

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

var (
	reTrademark = regexp.MustCompile(`(?i)\((?:r|tm|c)\)|[®™]`)
	reWSlash    = regexp.MustCompile(`(?i)\s+w/\s+.*$`)
	reWithGfx   = regexp.MustCompile(`(?i)\s+with\s+.*\bgraphics\b.*$`)
	reAtFreq    = regexp.MustCompile(`(?i)\s*@\s*\d+(?:[.,]\d+)?\s*[gmk]hz\b`)
	reCoreProc  = regexp.MustCompile(`(?i)\s+\d+-core processor\b`)
	reProcessor = regexp.MustCompile(`(?i)\s+processor\s*$`)
	reTrailing  = regexp.MustCompile(`(?i)\s+cpu\s*$`)
	reBrandMHz  = regexp.MustCompile(`(?i)@\s*(\d+(?:[.,]\d+)?)\s*([gmk])hz\b`)
)

// NormalizeCPUBrand strips marketing filler that the catalogue does not
// store: integrated-GPU tails, trademark tokens, the "@ 3.20GHz" suffix,
// and "N-Core Processor". The result is safe to send as cpu_brand.
// Applying it twice does not change the string.
func NormalizeCPUBrand(s string) string {
	s = cleanText(s, 0)
	s = reTrademark.ReplaceAllString(s, "")
	s = reWSlash.ReplaceAllString(s, "")
	s = reWithGfx.ReplaceAllString(s, "")
	s = reAtFreq.ReplaceAllString(s, "")
	s = reCoreProc.ReplaceAllString(s, "")
	s = reProcessor.ReplaceAllString(s, "")
	s = reTrailing.ReplaceAllString(s, "")
	return cleanText(s, 200)
}

// mhzFromBrand reads a trailing "@ 3.20GHz" from the raw OS string.
// Zero means the string has no frequency.
func mhzFromBrand(s string) int {
	m := reBrandMHz.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	f, err := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", "."), 64)
	if err != nil || f <= 0 || math.IsInf(f, 0) {
		return 0
	}
	switch strings.ToLower(m[2]) {
	case "g":
		f *= 1000
	case "k":
		f /= 1000
	}
	n := int(math.Round(f))
	if n < 1 || n > 20000 {
		return 0
	}
	return n
}
