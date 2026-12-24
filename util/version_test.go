package util

import "testing"

func TestVersionTag(t *testing.T) {
	tests := []struct {
		describe, module, commit string
		dirty                    bool
		want                     string
	}{
		{describe: "v0.6.0-13-gbdb8b38", module: "v0.6.1-0.20261224040332-bdb8b38d1e2f", want: "v0.6.0-13-gbdb8b38"},
		{describe: "v0.7.0", module: "v0.7.0", want: "v0.7.0"},
		{module: "v0.7.0", commit: "bdb8b38d1e2f", want: "v0.7.0"},
		{module: "v0.7.0+dirty", commit: "bdb8b38d1e2f", dirty: true, want: "v0.7.0-dirty"},
		{module: "v0.6.1-0.20261224040332-bdb8b38d1e2f", commit: "bdb8b38d1e2f", want: "dev-bdb8b38"},
		{module: "v0.6.1-0.20261224040332-bdb8b38d1e2f+dirty", commit: "bdb8b38d1e2f", dirty: true, want: "dev-bdb8b38-dirty"},
		{module: "(devel)", want: "unknown"},
	}
	for _, tt := range tests {
		if got := versionTag(tt.describe, tt.module, tt.commit, tt.dirty); got != tt.want {
			t.Errorf("versionTag(%q, %q, %q, %v) = %q, want %q", tt.describe, tt.module, tt.commit, tt.dirty, got, tt.want)
		}
	}
}

func TestReleaseBase(t *testing.T) {
	tests := map[string]string{
		"v0.6.0":                   "v0.6.0",
		"v0.6.0-13-gbdb8b38":       "v0.6.0",
		"v0.6.0-13-gbdb8b38-dirty": "v0.6.0",
		"v0.6.0-dirty":             "v0.6.0",
		"v0.7.0-rc.1":              "v0.7.0-rc.1",
		"v0.7.0-rc.1-2-gabcdef0":   "v0.7.0-rc.1",
		"dev-bdb8b38":              "",
		"bdb8b38":                  "",
		"unknown":                  "",
	}
	for tag, want := range tests {
		if got := ReleaseBase(tag); got != want {
			t.Errorf("ReleaseBase(%q) = %q, want %q", tag, got, want)
		}
	}
}

func TestCompareSemver(t *testing.T) {
	tests := []struct {
		a, b string
		want int
		ok   bool
	}{
		{"v0.6.0", "v0.6.0", 0, true},
		{"v0.6.0", "v0.7.0", -1, true},
		{"v0.10.0", "v0.9.0", 1, true}, // numeric, not string order
		{"v1.0.0", "v0.99.99", 1, true},
		{"v0.7.0-rc.1", "v0.7.0", -1, true},
		{"v0.7.0", "v0.7.0-rc.2", 1, true},
		{"v0.7.0-rc.1", "v0.7.0-rc.2", -1, true},
		{"v0.7.0", "three", 0, false},
	}
	for _, tt := range tests {
		got, ok := CompareSemver(tt.a, tt.b)
		if got != tt.want || ok != tt.ok {
			t.Errorf("CompareSemver(%q, %q) = %d, %v; want %d, %v", tt.a, tt.b, got, ok, tt.want, tt.ok)
		}
	}
}
