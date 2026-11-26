package cli

import (
	"regexp"
	"strings"
	"testing"
)

func TestRedactionPreservesLinesAndRemovesSecrets(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"", ""},
		{"sysname CORE\n\nreturn\n", "sysname CORE\n\nreturn\n"},
		{"Password SECRET\ninterface GE1\n community PRIVATE\n", "[敏感配置已隐藏]\ninterface GE1\n[敏感配置已隐藏]\n"},
		{"secret ONE\nsecret TWO", "[敏感配置已隐藏]\n[敏感配置已隐藏]"},
		{"界面\r\n\x1b[31mpass\x1b[0mword SECRET\r\nreturn", "界面\n[敏感配置已隐藏]\nreturn"},
		{"invalid \xff\nreturn", "invalid \ufffd\nreturn"},
		{"passX\bword SECRET", "[敏感配置已隐藏]"},
	} {
		if got := Redact(tc.input); got != tc.want {
			t.Errorf("Redact(%q) = %q; want %q", tc.input, got, tc.want)
		}
	}
}

func FuzzRedactMatchesLinePolicy(f *testing.F) {
	for _, seed := range []string{"", "sysname CORE\nreturn\n", "password cipher SECRET\r\n", "中文\xff\nsecret A\nsecret B", "\x1b]title\aoutput"} {
		f.Add(seed)
	}
	policy := regexp.MustCompile(`(?im)^.*(?:password|cipher|secret|community|private-key|public-key-code|authentication-key|pre-shared-key).*$`)
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > MaxOutput {
			t.Skip()
		}
		n := normalizer{}
		n.append([]byte(input))
		normalized := strings.ToValidUTF8(string(n.data), "\ufffd")
		if got := Normalize(input); got != normalized {
			t.Fatalf("normalization differs: %q != %q", got, normalized)
		}
		want := policy.ReplaceAllString(normalized, "[敏感配置已隐藏]")
		if got := Redact(input); got != want {
			t.Fatalf("redaction differs: %q != %q", got, want)
		}
	})
}
