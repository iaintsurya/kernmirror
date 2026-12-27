package report

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/iaintsurya/kernmirror/internal/diff"
)

func TestWriteJSON(t *testing.T) {
	r := diff.DiffReport{
		Verdict:        "identical",
		TotalSyscallsA: 10,
		TotalSyscallsB: 10,
	}
	var buf bytes.Buffer
	if err := WriteJSON(&buf, r); err != nil {
		t.Fatal(err)
	}
	var parsed diff.DiffReport
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if parsed.Verdict != "identical" {
		t.Errorf("Verdict = %q, want identical", parsed.Verdict)
	}
}

func TestExitCode(t *testing.T) {
	if ExitCode(diff.DiffReport{Verdict: "identical"}) != 0 {
		t.Error("identical should exit 0")
	}
	if ExitCode(diff.DiffReport{Verdict: "different"}) != 1 {
		t.Error("different should exit 1")
	}
}

func TestWriteText(t *testing.T) {
	r := diff.DiffReport{
		Verdict:        "different",
		TotalSyscallsA: 5,
		TotalSyscallsB: 3,
		SyscallDiffs: []diff.SyscallDiff{
			{Type: diff.ContractChange, Syscall: "openat", OpKey: `openat("/foo")`, ReturnA: 3, ReturnB: -1, ErrnoB: "ENOENT"},
		},
	}
	var buf bytes.Buffer
	WriteText(&buf, r)
	out := buf.String()
	if len(out) == 0 {
		t.Error("text output should not be empty")
	}
}
