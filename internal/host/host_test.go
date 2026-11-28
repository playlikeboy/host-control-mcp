package host

import (
	"testing"
)

func TestParseProcessStatHandlesParenthesesInName(t *testing.T) {
	got, err := ParseProcessStat("123 (worker (pool)) S 7 123 123 0 -1 4194304 12 0 0 0 4 2 0 0 20 0 1 0 999")
	if err != nil {
		t.Fatalf("ParseProcessStat() error = %v", err)
	}
	if got.Name != "worker (pool)" {
		t.Fatalf("name = %q, want %q", got.Name, "worker (pool)")
	}
	if got.State != "S" {
		t.Fatalf("state = %q, want S", got.State)
	}
	if got.PPID != 7 {
		t.Fatalf("ppid = %d, want 7", got.PPID)
	}
}

func TestParseOSRelease(t *testing.T) {
	got := parseOSRelease("NAME=\"Ubuntu\"\nVERSION_ID='24.04'\n# comment\n")
	if got["NAME"] != "Ubuntu" || got["VERSION_ID"] != "24.04" {
		t.Fatalf("unexpected parsed release: %#v", got)
	}
}
