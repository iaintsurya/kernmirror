package allowlist

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/iaintsurya/kernmirror/internal/diff"
)

func TestApplyIgnoreSyscall(t *testing.T) {
	al := &Allowlist{
		Rules: []Rule{
			{Syscall: "uname", Action: "ignore"},
		},
	}

	report := &diff.DiffReport{
		Verdict: "different",
		SyscallDiffs: []diff.SyscallDiff{
			{Type: diff.ContractChange, Syscall: "uname", ReturnA: 0, ReturnB: 1},
			{Type: diff.ContractChange, Syscall: "openat", ReturnA: 3, ReturnB: -1, ErrnoB: "ENOENT"},
		},
	}

	al.Apply(report)

	if len(report.SyscallDiffs) != 1 {
		t.Fatalf("got %d diffs, want 1 (uname should be filtered)", len(report.SyscallDiffs))
	}
	if report.SyscallDiffs[0].Syscall != "openat" {
		t.Errorf("remaining diff syscall = %q, want openat", report.SyscallDiffs[0].Syscall)
	}
	if report.NoiseFiltered != 1 {
		t.Errorf("NoiseFiltered = %d, want 1", report.NoiseFiltered)
	}
}

func TestLoadYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "allow.yaml")
	os.WriteFile(path, []byte(`rules:
  - syscall: clock_gettime
    action: ignore
  - syscall: getpid
    field: return
    action: ignore
`), 0644)

	al, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(al.Rules) != 2 {
		t.Fatalf("got %d rules, want 2", len(al.Rules))
	}
}

func TestApplyIgnoreReturnField(t *testing.T) {
	al := &Allowlist{
		Rules: []Rule{
			{Syscall: "getpid", Field: "return", Action: "ignore"},
		},
	}

	report := &diff.DiffReport{
		Verdict: "different",
		SyscallDiffs: []diff.SyscallDiff{
			{Type: diff.ContractChange, Syscall: "getpid", ReturnA: 100, ReturnB: 200},
			{Type: diff.ContractChange, Syscall: "openat", ReturnA: 3, ReturnB: -1, ErrnoB: "ENOENT"},
		},
	}

	al.Apply(report)

	if len(report.SyscallDiffs) != 1 {
		t.Fatalf("got %d diffs, want 1 (getpid return diff should be filtered)", len(report.SyscallDiffs))
	}
	if report.SyscallDiffs[0].Syscall != "openat" {
		t.Errorf("remaining diff syscall = %q, want openat", report.SyscallDiffs[0].Syscall)
	}
}

func TestApplyIgnoreErrnoField(t *testing.T) {
	al := &Allowlist{
		Rules: []Rule{
			{Syscall: "stat", Field: "errno", Action: "ignore"},
		},
	}

	report := &diff.DiffReport{
		Verdict: "different",
		SyscallDiffs: []diff.SyscallDiff{
			{Type: diff.ContractChange, Syscall: "stat", ErrnoA: "ENOENT", ErrnoB: "EACCES"},
		},
	}

	al.Apply(report)

	if len(report.SyscallDiffs) != 0 {
		t.Fatalf("got %d diffs, want 0 (errno diff should be filtered)", len(report.SyscallDiffs))
	}
}

func TestApplyUpdatesSummary(t *testing.T) {
	al := &Allowlist{
		Rules: []Rule{
			{Syscall: "uname", Action: "ignore"},
			{Syscall: "getpid", Action: "ignore"},
		},
	}

	report := &diff.DiffReport{
		Verdict: "different",
		Summary: "2 behavioral, 0 structural, 0 noise filtered, 0 dmesg",
		SyscallDiffs: []diff.SyscallDiff{
			{Type: diff.ContractChange, Severity: diff.SeverityHigh, Syscall: "uname"},
			{Type: diff.ContractChange, Severity: diff.SeverityHigh, Syscall: "getpid"},
		},
	}

	al.Apply(report)

	if report.Verdict != "identical" {
		t.Errorf("Verdict = %q, want identical", report.Verdict)
	}
	if report.Summary != "" {
		t.Errorf("Summary = %q, want empty after all diffs filtered", report.Summary)
	}
}

func TestApplyRecalcsSummaryPartial(t *testing.T) {
	al := &Allowlist{
		Rules: []Rule{
			{Syscall: "uname", Action: "ignore"},
		},
	}

	report := &diff.DiffReport{
		Verdict: "different",
		Summary: "2 behavioral, 0 structural, 0 noise filtered, 0 dmesg",
		SyscallDiffs: []diff.SyscallDiff{
			{Type: diff.ContractChange, Severity: diff.SeverityHigh, Syscall: "uname"},
			{Type: diff.ContractChange, Severity: diff.SeverityHigh, Syscall: "openat"},
		},
	}

	al.Apply(report)

	if report.Verdict != "different" {
		t.Errorf("Verdict = %q, want different", report.Verdict)
	}
	want := "1 behavioral, 0 structural, 1 noise filtered, 0 dmesg"
	if report.Summary != want {
		t.Errorf("Summary = %q, want %q", report.Summary, want)
	}
}

func TestEmptyAllowlist(t *testing.T) {
	al, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	report := &diff.DiffReport{
		Verdict:      "different",
		SyscallDiffs: []diff.SyscallDiff{{Type: diff.ContractChange, Syscall: "write"}},
	}
	al.Apply(report)
	if len(report.SyscallDiffs) != 1 {
		t.Error("empty allowlist should not filter anything")
	}
}

func TestLoadRejectsMistakes(t *testing.T) {
	for _, tc := range []struct{ name, yaml string }{
		{"misspelled syscall", "rules:\n  - sycall: getpid\n    action: ignore\n"},
		{"missing syscall", "rules:\n  - action: ignore\n"},
		{"misspelled field value", "rules:\n  - syscall: openat\n    field: retrun\n    action: ignore\n"},
		{"unknown action", "rules:\n  - syscall: openat\n    action: skip\n"},
		{"misspelled rules", "rule:\n  - syscall: openat\n    action: ignore\n"},
	} {
		path := filepath.Join(t.TempDir(), "allow.yaml")
		os.WriteFile(path, []byte(tc.yaml), 0644)
		if _, err := Load(path); err == nil {
			t.Errorf("%s: no error", tc.name)
		}
	}
}

func TestLoadAcceptsAnEmptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "allow.yaml")
	os.WriteFile(path, nil, 0644)
	if al, err := Load(path); err != nil || len(al.Rules) != 0 {
		t.Errorf("got %v, %v", al, err)
	}
}
