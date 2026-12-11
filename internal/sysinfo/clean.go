package sysinfo

import "strings"

func cleanText(s string, max int) string {
	s = strings.ToValidUTF8(s, "")
	s = strings.Join(strings.Fields(s), " ")
	if max > 0 && len(s) > max {
		s = strings.ToValidUTF8(s[:max], "")
		s = strings.TrimSpace(s)
	}
	return s
}
