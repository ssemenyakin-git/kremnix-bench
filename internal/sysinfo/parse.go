package sysinfo

import (
	"bufio"
	"encoding/json"
	"strconv"
	"strings"
)

func splitKV(line string) (string, string, bool) {
	i := strings.IndexByte(line, ':')
	if i < 0 {
		return "", "", false
	}
	return strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+1:]), true
}

// parseCPUBrand reads Linux /proc/cpuinfo. model name wins; ARM boards
// often only have Hardware or Model.
func parseCPUBrand(cpuinfo string) string {
	var hardware, model string
	sc := bufio.NewScanner(strings.NewReader(cpuinfo))
	for sc.Scan() {
		key, val, ok := splitKV(sc.Text())
		if !ok || val == "" {
			continue
		}
		switch strings.ToLower(key) {
		case "model name":
			return val
		case "hardware":
			if hardware == "" {
				hardware = val
			}
		case "model":
			if model == "" {
				model = val
			}
		}
	}
	if hardware != "" {
		return hardware
	}
	return model
}

// parseMemTotal reads MemTotal from /proc/meminfo. Linux reports kB,
// which are kibibytes.
func parseMemTotal(meminfo string) uint64 {
	sc := bufio.NewScanner(strings.NewReader(meminfo))
	for sc.Scan() {
		key, val, ok := splitKV(sc.Text())
		if !ok || key != "MemTotal" {
			continue
		}
		fields := strings.Fields(val)
		if len(fields) == 0 {
			return 0
		}
		n, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			return 0
		}
		return n * 1024
	}
	return 0
}

func quotedFields(s string) []string {
	var out []string
	for {
		i := strings.IndexByte(s, '"')
		if i < 0 {
			break
		}
		s = s[i+1:]
		j := strings.IndexByte(s, '"')
		if j < 0 {
			break
		}
		out = append(out, s[:j])
		s = s[j+1:]
	}
	return out
}

// parseLSPCI returns every VGA, 3D and Display device from `lspci -mm`.
// The caller drops virtual adapters and orders the rest.
func parseLSPCI(out string) []string {
	var names []string
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		fields := quotedFields(sc.Text())
		if len(fields) < 3 {
			continue
		}
		class := strings.ToLower(fields[0])
		if strings.Contains(class, "vga") || strings.Contains(class, "3d") || strings.Contains(class, "display") {
			names = append(names, fields[2])
		}
	}
	return names
}

// parseDisplaysJSON reads GPU models from `system_profiler
// SPDisplaysDataType -json`. Monitor entries under spdisplays_ndrvs are
// skipped when the controller itself has a model.
func parseDisplaysJSON(b []byte) []string {
	var root map[string]any
	if err := json.Unmarshal(b, &root); err != nil {
		return nil
	}
	items, _ := root["SPDisplaysDataType"].([]any)
	var names []string
	for _, item := range items {
		m, _ := item.(map[string]any)
		if s := firstString(m, "sppci_model"); s != "" {
			names = append(names, s)
			continue
		}
		if s := firstString(m, "_name"); s != "" {
			names = append(names, s)
		}
	}
	return names
}

func firstString(m map[string]any, keys ...string) string {
	if m == nil {
		return ""
	}
	for _, k := range keys {
		s, ok := m[k].(string)
		if ok {
			s = strings.TrimSpace(s)
			if s != "" {
				return s
			}
		}
	}
	return ""
}
