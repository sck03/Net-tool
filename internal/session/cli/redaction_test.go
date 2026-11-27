package cli

import (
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

func TestRedactionRemovesIndependentVendorCredentialFixtures(t *testing.T) {
	for _, line := range []string{
		" key authentication simple RADIUS-opaque-2026",
		"radius-server key 0 RADIUS-opaque-2026",
		"snmp-agent usm-user v3 operator group authentication-mode sha AUTH-opaque-2026 privacy-mode aes128 PRIV-opaque-2026",
		"snmp-server host 192.0.2.1 version 2c COMMUNITY-opaque-2026",
		"local-user operator password irreversible-cipher HASH-opaque-2026",
	} {
		if got := Redact("sysname CORE\n" + line + "\nreturn"); got != "sysname CORE\n[敏感配置已隐藏]\nreturn" {
			t.Fatalf("credential fixture leaked: %q", got)
		}
	}
}

func FuzzRedactPreservesStructure(f *testing.F) {
	for _, seed := range []string{"", "sysname CORE\nreturn\n", "password cipher SECRET\r\n", "中文\xff\nsecret A\nsecret B", "\x1b]title\aoutput"} {
		f.Add(seed)
	}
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
		got := Redact(input)
		if Redact(got) != got {
			t.Fatal("redaction is not idempotent")
		}
		before, after := strings.Split(normalized, "\n"), strings.Split(got, "\n")
		if len(before) != len(after) {
			t.Fatal("line structure changed")
		}
		for i, line := range after {
			if line != before[i] && line != "[敏感配置已隐藏]" {
				t.Fatal("partial secret or unrelated rewrite")
			}
		}
	})
}
