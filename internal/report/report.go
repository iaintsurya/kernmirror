package report

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/iaintsurya/kernmirror/internal/diff"
)

func WriteJSON(w io.Writer, r diff.DiffReport) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

func WriteText(w io.Writer, r diff.DiffReport) {
	fmt.Fprintf(w, "Verdict: %s\n", r.Verdict)
	fmt.Fprintf(w, "Syscalls: %d (A) / %d (B)\n", r.TotalSyscallsA, r.TotalSyscallsB)

	if r.NoiseFiltered > 0 {
		fmt.Fprintf(w, "Noise filtered: %d\n", r.NoiseFiltered)
	}

	if len(r.SyscallDiffs) > 0 {
		fmt.Fprintf(w, "\nSyscall differences (%d):\n", len(r.SyscallDiffs))
		for _, d := range r.SyscallDiffs {
			switch d.Type {
			case diff.ContractChange:
				fmt.Fprintf(w, "  [CONTRACT] %s: returned %d/%s (A) vs %d/%s (B)\n",
					d.OpKey, d.ReturnA, d.ErrnoA, d.ReturnB, d.ErrnoB)
			case diff.MissingOperation:
				fmt.Fprintf(w, "  [MISSING]  %s: present in A, absent in B\n", d.OpKey)
			case diff.AddedOperation:
				fmt.Fprintf(w, "  [ADDED]    %s: absent in A, present in B\n", d.OpKey)
			}
		}
	}

	if len(r.DmesgDiffs) > 0 {
		fmt.Fprintf(w, "\nDmesg differences (%d):\n", len(r.DmesgDiffs))
		for _, d := range r.DmesgDiffs {
			fmt.Fprintf(w, "  [%s] %s (%s)\n", d.Side, d.Message, d.Level)
		}
	}
}

func ExitCode(r diff.DiffReport) int {
	if r.Verdict == "identical" {
		return 0
	}
	return 1
}
