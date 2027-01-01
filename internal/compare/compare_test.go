package compare

import (
	"testing"

	"github.com/iaintsurya/kernmirror/internal/diff"
	"github.com/iaintsurya/kernmirror/internal/normalize"
	"github.com/iaintsurya/kernmirror/internal/trace"
)

func TestSameTraceProducesIdenticalVerdict(t *testing.T) {
	// Same-kernel control: feed identical events through the full
	// normalize → diff pipeline and assert no differences.
	events := []trace.SyscallEvent{
		{PID: 100, Timestamp: 1.0, Name: "openat", Args: `AT_FDCWD, "/etc/passwd", O_RDONLY`, Return: 3},
		{PID: 100, Timestamp: 1.1, Name: "read", Args: `3, 0x7fabcdef0000, 4096`, Return: 100},
		{PID: 100, Timestamp: 1.2, Name: "close", Args: "3", Return: 0},
		{PID: 100, Timestamp: 1.3, Name: "write", Args: `1, "done\n", 5`, Return: 5},
	}

	// Simulate a second boot: different PIDs, timestamps, pointers
	eventsB := []trace.SyscallEvent{
		{PID: 500, Timestamp: 9.0, Name: "openat", Args: `AT_FDCWD, "/etc/passwd", O_RDONLY`, Return: 3},
		{PID: 500, Timestamp: 9.5, Name: "read", Args: `3, 0x7f9999990000, 4096`, Return: 100},
		{PID: 500, Timestamp: 9.9, Name: "close", Args: "3", Return: 0},
		{PID: 500, Timestamp: 10.0, Name: "write", Args: `1, "done\n", 5`, Return: 5},
	}

	dmesg := []trace.DmesgEntry{
		{Timestamp: 0.1, Message: "Linux version 6.1.0", Level: "info"},
	}

	normA := normalize.Normalize(events)
	normB := normalize.Normalize(eventsB)
	normDmesgA := normalize.NormalizeDmesg(dmesg)
	normDmesgB := normalize.NormalizeDmesg(dmesg)

	report := diff.Compare(normA, normB, normDmesgA, normDmesgB)

	if report.Verdict != "identical" {
		t.Errorf("same-kernel control failed: verdict = %q, want identical", report.Verdict)
		for _, d := range report.SyscallDiffs {
			t.Errorf("  syscall diff: %s %s returnA=%d returnB=%d", d.Type, d.OpKey, d.ReturnA, d.ReturnB)
		}
	}
}

func TestDifferentReturnsProduceDiff(t *testing.T) {
	eventsA := []trace.SyscallEvent{
		{PID: 1, Name: "openat", Args: `AT_FDCWD, "/tmp/x", O_RDONLY`, Return: 3},
	}
	eventsB := []trace.SyscallEvent{
		{PID: 1, Name: "openat", Args: `AT_FDCWD, "/tmp/x", O_RDONLY`, Return: -1, Errno: "ENOENT"},
	}

	normA := normalize.Normalize(eventsA)
	normB := normalize.Normalize(eventsB)

	report := diff.Compare(normA, normB, nil, nil)

	if report.Verdict != "different" {
		t.Errorf("verdict = %q, want different", report.Verdict)
	}
	if len(report.SyscallDiffs) != 1 {
		t.Fatalf("got %d diffs, want 1", len(report.SyscallDiffs))
	}
	if report.SyscallDiffs[0].Type != diff.ContractChange {
		t.Errorf("type = %q, want contract_change", report.SyscallDiffs[0].Type)
	}
}

func TestEmptyTracesAreRejected(t *testing.T) {
	some := []trace.SyscallEvent{{PID: 1, Name: "close", Args: "3"}}
	for _, tc := range []struct {
		name    string
		a, b    []trace.SyscallEvent
		wantErr bool
	}{
		{"both ran", some, some, false},
		{"A empty", nil, some, true},
		{"B empty", some, nil, true},
		{"both empty", nil, nil, true},
	} {
		if err := checkTraces(tc.a, tc.b); (err != nil) != tc.wantErr {
			t.Errorf("%s: err = %v, want error: %v", tc.name, err, tc.wantErr)
		}
	}
}
