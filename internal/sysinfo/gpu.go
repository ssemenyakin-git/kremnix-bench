package sysinfo

import (
	"sort"
	"strings"
)

// SelectGPUs drops virtual and basic adapters, then puts discrete
// chips ahead of the integrated ones. Names are cleaned and de-duplicated.
func SelectGPUs(raw []string) []string {
	var kept []string
	seen := map[string]bool{}
	for _, s := range raw {
		s = cleanText(s, 160)
		if s == "" || isVirtualGPU(s) {
			continue
		}
		key := strings.ToLower(s)
		if seen[key] {
			continue
		}
		seen[key] = true
		kept = append(kept, s)
	}
	sort.SliceStable(kept, func(i, j int) bool {
		return gpuRank(kept[i]) < gpuRank(kept[j])
	})
	return kept
}

// JoinGPUs is the single line shown in the window and the console.
func JoinGPUs(names []string) string {
	return cleanText(strings.Join(names, " + "), 300)
}

func isVirtualGPU(name string) bool {
	low := strings.ToLower(name)
	needles := []string{
		"hyper-v",
		"hyperv",
		"microsoft basic display",
		"microsoft basic render",
		"basic display",
		"basic render",
		"microsoft remote display",
		"remote display",
		"remote desktop",
		"vmware",
		"virtualbox",
		"vbox",
		"qxl",
		"virtio",
		"llvmpipe",
		"parallels",
	}
	for _, n := range needles {
		if strings.Contains(low, n) {
			return true
		}
	}
	return strings.Contains(low, "rdp")
}

// gpuRank is 0 for a discrete chip and 1 for everything else, so a
// stable sort keeps the discrete adapters in front.
func gpuRank(name string) int {
	low := strings.ToLower(name)
	discrete := []string{
		"nvidia",
		"geforce",
		"quadro",
		"tesla",
		"gtx",
		"rtx",
		"radeon rx",
		"radeon pro",
		"radeon vii",
		"radeon instinct",
		"firepro",
		"intel arc",
		"arc a",
		"arc b",
	}
	for _, n := range discrete {
		if strings.Contains(low, n) {
			return 0
		}
	}
	return 1
}
