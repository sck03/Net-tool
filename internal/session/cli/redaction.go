package cli

import (
	"regexp"
	"strings"
)

var secretMarker = regexp.MustCompile(`(?i)password|cipher|secret|community|private-key|public-key-code|authentication-key|pre-shared-key|\bkey\b|^\s*(?:snmp-agent usm-user|snmp-server (?:host|user))\b`)

// Redact is applied to complete bounded responses before UI or diagnostic output.
// Scan each line once, copying only when a secret marker requires replacement.
func Redact(v string) string {
	v = Normalize(v)
	var out strings.Builder
	offset, copied := 0, 0
	for line := range strings.SplitSeq(v, "\n") {
		if secretMarker.MatchString(line) {
			if out.Len() == 0 {
				out.Grow(len(v))
			}
			out.WriteString(v[copied:offset])
			out.WriteString("[敏感配置已隐藏]")
			copied = offset + len(line)
		}
		offset += len(line) + 1
	}
	if out.Len() == 0 {
		return v
	}
	out.WriteString(v[copied:])
	return out.String()
}
