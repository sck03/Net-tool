package commands

import (
	"regexp"
	"strings"
)

var versionSignatures = []struct {
	vendor, prefix string
	pattern        *regexp.Regexp
}{
	{"h3c", "comware", regexp.MustCompile(`(?i)\bComware(?:\s+Platform)?\s+Software,?\s*Version\s+([0-9]+)\.`)},
	{"huawei", "vrp", regexp.MustCompile(`(?i)\bVRP\s*\(R\)\s*software,\s*Version\s+([0-9]+)\.`)},
	{"ruijie", "rgos", regexp.MustCompile(`(?i)\b(?:RGOS(?:\s+Software)?\s*,?\s*(?:Version)?\s*[:=]?\s*|System\s+software\s+version\s*[:=]\s*)([0-9]+)\.`)},
}

// IdentifyVersion requires both a vendor marker and its OS version signature.
// Unknown majors and conflicting signatures never fall back to a nearby family.
func IdentifyVersion(output string) string {
	lower := strings.ToLower(output)
	platform := ""
	for _, signature := range versionSignatures {
		if !strings.Contains(lower, signature.vendor) {
			continue
		}
		for _, match := range signature.pattern.FindAllStringSubmatch(output, -1) {
			candidate := signature.prefix + match[1]
			if _, known := Lookup(candidate); !known || (platform != "" && platform != candidate) {
				return ""
			}
			platform = candidate
		}
	}
	return platform
}
