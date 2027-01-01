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

func TestClassifyLevelNoFalseMatch(t *testing.T) {
	cases := []struct {
		msg  string
		want string
	}{
		{"Loading firmware bug workaround", "info"},
		{"Setting error reporting level", "info"},
		{"ACPI: Added _OSI(Linux-Dell-Video)", "info"},
		{"WARNING: something bad", "warn"},
		{"BUG: unable to handle page fault", "error"},
		{"Call Trace:", "error"},
		{"Oops: 0002 [#1] SMP NOPTI", "error"},
		{"Internal error: Oops: 0000000096000004 [#1] SMP", "error"},
		{"general protection fault: 0000 [#1] SMP", "error"},
		{"kernel BUG at mm/slub.c:123!", "error"},
		{"Kernel panic - not syncing: Fatal exception", "error"},
		{"UBSAN: array-index-out-of-bounds in net/core/filter.c:12:3", "error"},
		{"watchdog: BUG: soft lockup - CPU#0 stuck for 22s!", "error"},
		{"INFO: task sh:123 blocked for more than 120 seconds.", "error"},
		{"rcu: INFO: rcu_preempt self-detected stall on CPU", "error"},
		{"rcu: Hierarchical RCU implementation.", "info"},
		{"watchdog: Delayed init of the lockup detector failed", "info"},
	}
	for _, tc := range cases {
		got := classifyLevel(tc.msg)
		if got != tc.want {
			t.Errorf("classifyLevel(%q) = %q, want %q", tc.msg, got, tc.want)
		}
	}
}

// kernels built with CONFIG_PRINTK_CALLER print the thread or CPU after the timestamp
func TestParseDmesgWithCaller(t *testing.T) {
	input := `[    0.100000] [      T1] WARNING: CPU: 0 PID: 1 at foo
[    0.100000][    C0] WARNING: CPU: 0 PID: 1 at foo
`
	entries, err := ParseDmesg(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(entries))
	}
	for _, e := range entries {
		if e.Level != "warn" || e.Message != "WARNING: CPU: 0 PID: 1 at foo" {
			t.Errorf("got %+v", e)
		}
	}
}
