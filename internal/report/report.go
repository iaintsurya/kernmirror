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
	fmt.Fprintf(w, "\n  Verdict:        %s\n", r.Verdict)
	fmt.Fprintf(w, "  Syscalls:       %d (A) / %d (B)\n", r.TotalSyscallsA, r.TotalSyscallsB)
	fmt.Fprintf(w, "  Differences:    %d syscall, %d dmesg\n", len(r.SyscallDiffs), len(r.DmesgDiffs))
	if r.NoiseFiltered > 0 {
		fmt.Fprintf(w, "  Noise filtered: %d\n", r.NoiseFiltered)
	}

	if len(r.SyscallDiffs) > 0 {
		fmt.Fprintf(w, "\n  Syscall differences:\n")
		for _, d := range r.SyscallDiffs {
			switch d.Type {
			case diff.ContractChange:
				fmt.Fprintf(w, "    CONTRACT  %s\n", d.Syscall)
				fmt.Fprintf(w, "              A returned %d %s\n", d.ReturnA, d.ErrnoA)
				fmt.Fprintf(w, "              B returned %d %s\n", d.ReturnB, d.ErrnoB)
			case diff.MissingOperation:
				fmt.Fprintf(w, "    MISSING   %s(%s)\n", d.Syscall, truncate(d.Args, 60))
				fmt.Fprintf(w, "              present in A, absent in B\n")
			case diff.AddedOperation:
				fmt.Fprintf(w, "    ADDED     %s(%s)\n", d.Syscall, truncate(d.Args, 60))
				fmt.Fprintf(w, "              absent in A, present in B\n")
			}
		}
	}

	if len(r.DmesgDiffs) > 0 {
		fmt.Fprintf(w, "\n  Dmesg differences:\n")
		for _, d := range r.DmesgDiffs {
			fmt.Fprintf(w, "    %-14s [%s] %s\n", d.Side, d.Level, truncate(d.Message, 60))
		}
	}

	fmt.Fprintln(w)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func ExitCode(r diff.DiffReport) int {
	if r.Verdict == "identical" {
		return 0
	}
	return 1
}
