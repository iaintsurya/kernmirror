package diff

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/iaintsurya/kernmirror/internal/normalize"
	"github.com/iaintsurya/kernmirror/internal/trace"
)

func TestSeverityJSONRoundTrip(t *testing.T) {
	d := SyscallDiff{Severity: SeverityLow, Syscall: "mmap"}
	data, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"severity":"low"`) {
		t.Errorf("JSON = %s, want severity:low", data)
	}

	var got SyscallDiff
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Severity != SeverityLow {
		t.Errorf("round-trip: Severity = %d, want SeverityLow", got.Severity)
	}
}

func TestIdenticalTraces(t *testing.T) {
	events := []normalize.NormalizedEvent{
		{LogicalPID: 0, Name: "openat", Args: `AT_FDCWD, "/etc/passwd", O_RDONLY`, Return: 3, OpKey: `openat(AT_FDCWD, "/etc/passwd", O_RDONLY)`},
		{LogicalPID: 0, Name: "close", Args: "3", Return: 0, OpKey: "close(3)"},
	}
	report := Compare(events, events, nil, nil)
	if report.Verdict != "identical" {
		t.Errorf("Verdict = %q, want identical", report.Verdict)
	}
	if len(report.SyscallDiffs) != 0 {
		t.Errorf("got %d diffs, want 0", len(report.SyscallDiffs))
	}
}

func TestContractChange(t *testing.T) {
	a := []normalize.NormalizedEvent{
		{Name: "openat", Args: `AT_FDCWD, "/tmp/test"`, Return: 3, OpKey: `openat(AT_FDCWD, "/tmp/test")`},
	}
	b := []normalize.NormalizedEvent{
		{Name: "openat", Args: `AT_FDCWD, "/tmp/test"`, Return: -1, Errno: "EACCES", OpKey: `openat(AT_FDCWD, "/tmp/test")`},
	}
	report := Compare(a, b, nil, nil)
	if report.Verdict != "different" {
		t.Errorf("Verdict = %q, want different", report.Verdict)
	}
	if len(report.SyscallDiffs) != 1 {
		t.Fatalf("got %d diffs, want 1", len(report.SyscallDiffs))
	}
	if report.SyscallDiffs[0].Type != ContractChange {
		t.Errorf("type = %q, want contract_change", report.SyscallDiffs[0].Type)
	}
}

func TestMissingOperation(t *testing.T) {
	a := []normalize.NormalizedEvent{
		{Name: "write", Args: `1, "hi"`, Return: 2, OpKey: `write(1, "hi")`},
	}
	var b []normalize.NormalizedEvent
	report := Compare(a, b, nil, nil)
	if report.Verdict != "different" {
		t.Errorf("Verdict = %q, want different", report.Verdict)
	}
	found := false
	for _, d := range report.SyscallDiffs {
		if d.Type == MissingOperation {
			found = true
		}
	}
	if !found {
		t.Error("expected MissingOperation diff")
	}
}

func TestDmesgDiff(t *testing.T) {
	dmesgA := []trace.DmesgEntry{
		{Message: "Normal boot", Level: "info"},
	}
	dmesgB := []trace.DmesgEntry{
		{Message: "Normal boot", Level: "info"},
		{Message: "WARNING: something bad", Level: "warn"},
	}
	report := Compare(nil, nil, dmesgA, dmesgB)
	if report.Verdict != "different" {
		t.Errorf("Verdict = %q, want different", report.Verdict)
	}
	if len(report.DmesgDiffs) != 1 {
		t.Fatalf("got %d dmesg diffs, want 1", len(report.DmesgDiffs))
	}
	if report.DmesgDiffs[0].Side != "b_only" {
		t.Errorf("Side = %q, want b_only", report.DmesgDiffs[0].Side)
	}
}

func TestDmesgInfoOnlyFiltered(t *testing.T) {
	dmesgA := []trace.DmesgEntry{
		{Message: "Boot message A", Level: "info"},
	}
	dmesgB := []trace.DmesgEntry{
		{Message: "Boot message B", Level: "info"},
	}
	report := Compare(nil, nil, dmesgA, dmesgB)
	if report.Verdict != "identical" {
		t.Errorf("Verdict = %q, want identical (info-only dmesg diffs should be filtered)", report.Verdict)
	}
	if report.NoiseFiltered != 2 {
		t.Errorf("NoiseFiltered = %d, want 2", report.NoiseFiltered)
	}
}

func TestSeverityClassification(t *testing.T) {
	a := []normalize.NormalizedEvent{
		{Name: "openat", Args: `"/foo"`, Return: -1, Errno: "ENOENT", OpKey: `openat("/foo")`},
		{Name: "mmap", Args: "NULL, 4096", Return: 0, OpKey: "mmap(NULL, 4096)"},
	}
	var b []normalize.NormalizedEvent
	report := Compare(a, b, nil, nil)
	if len(report.SyscallDiffs) != 2 {
		t.Fatalf("got %d diffs, want 2", len(report.SyscallDiffs))
	}
	// high severity should sort first
	if report.SyscallDiffs[0].Severity != SeverityHigh {
		t.Errorf("first diff severity = %d, want SeverityHigh (error return)", report.SyscallDiffs[0].Severity)
	}
	if report.SyscallDiffs[1].Severity != SeverityLow {
		t.Errorf("second diff severity = %d, want SeverityLow (success return)", report.SyscallDiffs[1].Severity)
	}
}

func TestCoarseMatchingAbsorbsStructuralNoise(t *testing.T) {
	a := []normalize.NormalizedEvent{
		{Name: "mmap", Args: "NULL, 2239312, PROT_READ", Return: 0, OpKey: "mmap(NULL, 2239312, PROT_READ)"},
	}
	b := []normalize.NormalizedEvent{
		{Name: "mmap", Args: "NULL, 2244408, PROT_READ", Return: 0, OpKey: "mmap(NULL, 2244408, PROT_READ)"},
	}
	report := Compare(a, b, nil, nil)
	if len(report.SyscallDiffs) != 0 {
		t.Errorf("got %d diffs, want 0 (structural noise should be absorbed)", len(report.SyscallDiffs))
	}
	if report.NoiseFiltered != 2 {
		t.Errorf("NoiseFiltered = %d, want 2", report.NoiseFiltered)
	}
}

func TestDmesgDuplicateCounts(t *testing.T) {
	dmesgA := []trace.DmesgEntry{
		{Message: "WARNING: something", Level: "warn"},
		{Message: "WARNING: something", Level: "warn"},
		{Message: "WARNING: something", Level: "warn"},
	}
	dmesgB := []trace.DmesgEntry{
		{Message: "WARNING: something", Level: "warn"},
	}
	report := Compare(nil, nil, dmesgA, dmesgB)
	if report.Verdict != "different" {
		t.Errorf("Verdict = %q, want different (3 vs 1 occurrences)", report.Verdict)
	}
	if len(report.DmesgDiffs) != 1 {
		t.Fatalf("got %d dmesg diffs, want 1", len(report.DmesgDiffs))
	}
	d := report.DmesgDiffs[0]
	if d.CountA != 3 || d.CountB != 1 {
		t.Errorf("counts = %d/%d, want 3/1", d.CountA, d.CountB)
	}
	if d.Side != "count_changed" {
		t.Errorf("Side = %q, want count_changed", d.Side)
	}
}

func TestDiffOutputIsDeterministic(t *testing.T) {
	a := []normalize.NormalizedEvent{
		{Name: "aaa", Args: "x", Return: 0, OpKey: "aaa(x)"},
		{Name: "zzz", Args: "y", Return: 0, OpKey: "zzz(y)"},
		{Name: "mmm", Args: "z", Return: 0, OpKey: "mmm(z)"},
	}
	var b []normalize.NormalizedEvent

	// run 20 times, verify same order every time
	first := Compare(a, b, nil, nil)
	for i := 0; i < 20; i++ {
		got := Compare(a, b, nil, nil)
		for j, d := range got.SyscallDiffs {
			if d.OpKey != first.SyscallDiffs[j].OpKey {
				t.Fatalf("run %d: diff %d has OpKey %q, first run had %q", i, j, d.OpKey, first.SyscallDiffs[j].OpKey)
			}
		}
	}
}

func TestEmptyReportHasEmptySlicesNotNil(t *testing.T) {
	report := Compare(nil, nil, nil, nil)
	if report.SyscallDiffs == nil {
		t.Error("SyscallDiffs should be [] not nil")
	}
	if report.DmesgDiffs == nil {
		t.Error("DmesgDiffs should be [] not nil")
	}
}

func TestDifferentExitCodesAreADifference(t *testing.T) {
	r := Compare(nil, nil, nil, nil)
	if r.Verdict != "identical" {
		t.Fatalf("verdict = %q before, want identical", r.Verdict)
	}
	r.ExitCodeB = 139
	r.SetVerdict()
	if r.Verdict != "different" || r.Summary == "" {
		t.Errorf("verdict = %q, summary = %q", r.Verdict, r.Summary)
	}
}
