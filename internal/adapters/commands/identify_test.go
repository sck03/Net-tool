package commands

import "testing"

func TestIdentifyVersionRequiresUnambiguousVendorAndMajor(t *testing.T) {
	for _, tc := range []struct{ output, want string }{
		{"H3C Comware Software, Version 5.20, Release 2220\nBootROM Version 7.10", "comware5"},
		{"H3C Comware Platform Software, Version 7.1.070, Release 0821", "comware7"},
		{"Huawei Versatile Routing Platform\nVRP (R) software, Version 5.170 (V200R010C00SPC600)", "vrp5"},
		{"Huawei\nVRP (R) software, Version 8.180 (V200R005C10)", "vrp8"},
		{"Ruijie Networks\nSystem software version : 11.4(1)B74P22", "rgos11"},
		{"Ruijie Networks\nSystem software version : RGOS 12.6(1)B0101", "rgos12"},
		{"H3C Comware Software, Version 9.1", ""},
		{"Huawei VRP (R) software, Version 9.0", ""},
		{"Ruijie RGOS Software, Version 10.4", ""},
		{"Other VRP (R) software, Version 5.170", ""},
		{"H3C BootROM Version 5.0", ""},
		{"H3C Comware Software, Version 5.20\nH3C Comware Software, Version 7.1", ""},
		{"Huawei VRP (R) software, Version 5.1\nRuijie RGOS Software, Version 12.0", ""},
	} {
		if got := IdentifyVersion(tc.output); got != tc.want {
			t.Errorf("%q: got %q, want %q", tc.output, got, tc.want)
		}
	}
}
