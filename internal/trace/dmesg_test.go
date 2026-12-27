package trace

import (
	"strings"
	"testing"
)

func TestParseDmesg(t *testing.T) {
	input := `[    0.000000] Linux version 6.1.0
[    1.234567] WARNING: CPU: 0 PID: 1 at some_func
[    2.000000] Normal boot message
`
	entries, err := ParseDmesg(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("got %d entries, want 3", len(entries))
	}
	if entries[1].Level != "warn" {
		t.Errorf("entries[1].Level = %q, want warn", entries[1].Level)
	}
	if entries[0].Level != "info" {
		t.Errorf("entries[0].Level = %q, want info", entries[0].Level)
	}
}
