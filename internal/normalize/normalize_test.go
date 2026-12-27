package normalize

import (
	"testing"

	"github.com/iaintsurya/kernmirror/internal/trace"
)

func TestNormalizePIDs(t *testing.T) {
	events := []trace.SyscallEvent{
		{PID: 999, Name: "write", Args: `1, "hi", 2`, Return: 2},
		{PID: 1001, Name: "read", Args: `0, "x", 1`, Return: 1},
		{PID: 999, Name: "close", Args: "1", Return: 0},
	}
	norm := Normalize(events)
	if norm[0].LogicalPID != 0 {
		t.Errorf("first event PID = %d, want 0", norm[0].LogicalPID)
	}
	if norm[1].LogicalPID != 1 {
		t.Errorf("second event PID = %d, want 1", norm[1].LogicalPID)
	}
	if norm[2].LogicalPID != 0 {
		t.Errorf("third event PID = %d, want 0 (same process as first)", norm[2].LogicalPID)
	}
}

func TestNormalizePointers(t *testing.T) {
	events := []trace.SyscallEvent{
		{PID: 1, Name: "mmap", Args: `0x7f1234567890, 4096, PROT_READ`, Return: 0},
	}
	norm := Normalize(events)
	if norm[0].Args != `<ptr>, 4096, PROT_READ` {
		t.Errorf("Args = %q, want pointers replaced", norm[0].Args)
	}
}

func TestNormalizeFDs(t *testing.T) {
	events := []trace.SyscallEvent{
		{PID: 1, Name: "read", Args: `3, "buf", 1024`, Return: 100},
	}
	norm := Normalize(events)
	if norm[0].Args != `<fd>, "buf", 1024` {
		t.Errorf("Args = %q, want fd normalized", norm[0].Args)
	}
}

func TestNormalizeKeepsStdFDs(t *testing.T) {
	events := []trace.SyscallEvent{
		{PID: 1, Name: "write", Args: `1, "hi", 2`, Return: 2},
	}
	norm := Normalize(events)
	if norm[0].Args != `1, "hi", 2` {
		t.Errorf("Args = %q, want stdin/stdout/stderr fd preserved", norm[0].Args)
	}
}

func TestIdenticalTracesNormalizeIdentically(t *testing.T) {
	eventsA := []trace.SyscallEvent{
		{PID: 100, Timestamp: 1.0, Name: "openat", Args: `AT_FDCWD, "/etc/passwd", O_RDONLY`, Return: 3},
		{PID: 100, Timestamp: 1.1, Name: "read", Args: `3, 0x7fabcdef0000, 4096`, Return: 100},
		{PID: 100, Timestamp: 1.2, Name: "close", Args: "3", Return: 0},
	}
	eventsB := []trace.SyscallEvent{
		{PID: 500, Timestamp: 9.0, Name: "openat", Args: `AT_FDCWD, "/etc/passwd", O_RDONLY`, Return: 3},
		{PID: 500, Timestamp: 9.5, Name: "read", Args: `3, 0x7f9999990000, 4096`, Return: 100},
		{PID: 500, Timestamp: 9.9, Name: "close", Args: "3", Return: 0},
	}

	normA := Normalize(eventsA)
	normB := Normalize(eventsB)

	if len(normA) != len(normB) {
		t.Fatalf("lengths differ: %d vs %d", len(normA), len(normB))
	}
	for i := range normA {
		if normA[i].OpKey != normB[i].OpKey {
			t.Errorf("event %d: OpKey %q != %q", i, normA[i].OpKey, normB[i].OpKey)
		}
	}
}
