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
	if r.ExitCodeA != r.ExitCodeB {
		fmt.Fprintf(w, "  Exit codes:     %d (A) / %d (B)\n", r.ExitCodeA, r.ExitCodeB)
	}
	if r.Summary != "" {
		fmt.Fprintf(w, "  Summary:        %s\n", r.Summary)
	}
	if r.NoiseFiltered > 0 {
		fmt.Fprintf(w, "  Noise filtered: %d\n", r.NoiseFiltered)
	}

	// Show high-severity diffs first
	var high, low []diff.SyscallDiff
	for _, d := range r.SyscallDiffs {
		if d.Severity == diff.SeverityHigh {
			high = append(high, d)
		} else {
			low = append(low, d)
		}
	}

	if len(high) > 0 {
		fmt.Fprintf(w, "\n  Behavioral changes (%d):\n", len(high))
		for _, d := range high {
			writeDiff(w, d)
		}
	}

	if len(low) > 0 {
		fmt.Fprintf(w, "\n  Structural differences (%d):\n", len(low))
		if len(low) > 10 {
			for _, d := range low[:10] {
				writeDiff(w, d)
			}
			fmt.Fprintf(w, "    ... and %d more (use --format json for full list)\n", len(low)-10)
		} else {
			for _, d := range low {
				writeDiff(w, d)
			}
		}
	}

	if len(r.DmesgDiffs) > 0 {
		fmt.Fprintf(w, "\n  Dmesg differences (%d):\n", len(r.DmesgDiffs))
		for _, d := range r.DmesgDiffs {
			fmt.Fprintf(w, "    %-14s [%s] %s\n", d.Side, d.Level, truncate(d.Message, 60))
		}
	}

	fmt.Fprintln(w)
}

func writeDiff(w io.Writer, d diff.SyscallDiff) {
	switch d.Type {
	case diff.ContractChange:
		fmt.Fprintf(w, "    CONTRACT  %s(%s)\n", d.Syscall, truncate(d.Args, 50))
		fmt.Fprintf(w, "              A returned %d %s\n", d.ReturnA, d.ErrnoA)
		fmt.Fprintf(w, "              B returned %d %s\n", d.ReturnB, d.ErrnoB)
	case diff.MissingOperation:
		fmt.Fprintf(w, "    MISSING   %s(%s)\n", d.Syscall, truncate(d.Args, 50))
		fmt.Fprintf(w, "              in A only, returned %d %s\n", d.ReturnA, d.ErrnoA)
	case diff.AddedOperation:
		fmt.Fprintf(w, "    ADDED     %s(%s)\n", d.Syscall, truncate(d.Args, 50))
		fmt.Fprintf(w, "              in B only, returned %d %s\n", d.ReturnB, d.ErrnoB)
	}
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
