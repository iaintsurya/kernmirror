package diff

import (
	"github.com/iaintsurya/kernmirror/internal/normalize"
	"github.com/iaintsurya/kernmirror/internal/trace"
)

type DiffType string

const (
	ContractChange   DiffType = "contract_change"
	NewWarning       DiffType = "new_warning"
	MissingOperation DiffType = "missing_operation"
	AddedOperation   DiffType = "added_operation"
)

type SyscallDiff struct {
	Type    DiffType `json:"type"`
	Syscall string   `json:"syscall"`
	Args    string   `json:"args"`
	ReturnA int      `json:"return_a,omitempty"`
	ReturnB int      `json:"return_b,omitempty"`
	ErrnoA  string   `json:"errno_a,omitempty"`
	ErrnoB  string   `json:"errno_b,omitempty"`
	OpKey   string   `json:"op_key"`
}

type DmesgDiff struct {
	Type    DiffType `json:"type"`
	Message string   `json:"message"`
	Level   string   `json:"level"`
	Side    string   `json:"side"` // "a_only" or "b_only"
}

type DiffReport struct {
	Verdict          string        `json:"verdict"` // "identical", "different"
	SyscallDiffs     []SyscallDiff `json:"syscall_differences"`
	DmesgDiffs       []DmesgDiff   `json:"dmesg_differences"`
	NoiseFiltered    int           `json:"noise_filtered"`
	TotalSyscallsA   int           `json:"total_syscalls_a"`
	TotalSyscallsB   int           `json:"total_syscalls_b"`
}

func Compare(a, b []normalize.NormalizedEvent, dmesgA, dmesgB []trace.DmesgEntry) DiffReport {
	report := DiffReport{
		TotalSyscallsA: len(a),
		TotalSyscallsB: len(b),
	}

	// group events by OpKey
	groupA := groupByOpKey(a)
	groupB := groupByOpKey(b)

	// find all unique keys
	allKeys := map[string]bool{}
	for k := range groupA {
		allKeys[k] = true
	}
	for k := range groupB {
		allKeys[k] = true
	}

	for key := range allKeys {
		eventsA := groupA[key]
		eventsB := groupB[key]

		if len(eventsA) == 0 {
			// added in B
			for _, ev := range eventsB {
				report.SyscallDiffs = append(report.SyscallDiffs, SyscallDiff{
					Type:    AddedOperation,
					Syscall: ev.Name,
					Args:    ev.Args,
					ReturnB: ev.Return,
					ErrnoB:  ev.Errno,
					OpKey:   key,
				})
			}
			continue
		}

		if len(eventsB) == 0 {
			// missing in B
			for _, ev := range eventsA {
				report.SyscallDiffs = append(report.SyscallDiffs, SyscallDiff{
					Type:    MissingOperation,
					Syscall: ev.Name,
					Args:    ev.Args,
					ReturnA: ev.Return,
					ErrnoA:  ev.Errno,
					OpKey:   key,
				})
			}
			continue
		}

		// compare paired events
		minLen := len(eventsA)
		if len(eventsB) < minLen {
			minLen = len(eventsB)
		}

		for i := 0; i < minLen; i++ {
			ea := eventsA[i]
			eb := eventsB[i]
			if ea.Return != eb.Return || ea.Errno != eb.Errno {
				report.SyscallDiffs = append(report.SyscallDiffs, SyscallDiff{
					Type:    ContractChange,
					Syscall: ea.Name,
					Args:    ea.Args,
					ReturnA: ea.Return,
					ReturnB: eb.Return,
					ErrnoA:  ea.Errno,
					ErrnoB:  eb.Errno,
					OpKey:   key,
				})
			}
		}

		// extra events in one side
		for i := minLen; i < len(eventsA); i++ {
			report.SyscallDiffs = append(report.SyscallDiffs, SyscallDiff{
				Type:    MissingOperation,
				Syscall: eventsA[i].Name,
				Args:    eventsA[i].Args,
				ReturnA: eventsA[i].Return,
				ErrnoA:  eventsA[i].Errno,
				OpKey:   key,
			})
		}
		for i := minLen; i < len(eventsB); i++ {
			report.SyscallDiffs = append(report.SyscallDiffs, SyscallDiff{
				Type:    AddedOperation,
				Syscall: eventsB[i].Name,
				Args:    eventsB[i].Args,
				ReturnB: eventsB[i].Return,
				ErrnoB:  eventsB[i].Errno,
				OpKey:   key,
			})
		}
	}

	// dmesg diff
	dmesgSet := map[string]trace.DmesgEntry{}
	for _, e := range dmesgA {
		dmesgSet[e.Message] = e
	}
	for _, e := range dmesgB {
		if _, ok := dmesgSet[e.Message]; ok {
			delete(dmesgSet, e.Message) // present in both
		} else {
			report.DmesgDiffs = append(report.DmesgDiffs, DmesgDiff{
				Type:    NewWarning,
				Message: e.Message,
				Level:   e.Level,
				Side:    "b_only",
			})
		}
	}
	for msg, e := range dmesgSet {
		report.DmesgDiffs = append(report.DmesgDiffs, DmesgDiff{
			Type:    NewWarning,
			Message: msg,
			Level:   e.Level,
			Side:    "a_only",
		})
	}

	if len(report.SyscallDiffs) == 0 && len(report.DmesgDiffs) == 0 {
		report.Verdict = "identical"
	} else {
		report.Verdict = "different"
	}

	return report
}

func groupByOpKey(events []normalize.NormalizedEvent) map[string][]normalize.NormalizedEvent {
	m := map[string][]normalize.NormalizedEvent{}
	for _, e := range events {
		if e.Signal != "" {
			continue // skip signals for syscall comparison
		}
		m[e.OpKey] = append(m[e.OpKey], e)
	}
	return m
}
