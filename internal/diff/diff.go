package diff

import (
	"sort"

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
	ReturnA int      `json:"return_a"`
	ReturnB int      `json:"return_b"`
	ErrnoA  string   `json:"errno_a"`
	ErrnoB  string   `json:"errno_b"`
	OpKey   string   `json:"op_key"`
}

type DmesgDiff struct {
	Type    DiffType `json:"type"`
	Message string   `json:"message"`
	Level   string   `json:"level"`
	Side    string   `json:"side"`  // "a_only" or "b_only"
	CountA  int      `json:"count_a,omitempty"`
	CountB  int      `json:"count_b,omitempty"`
}

type DiffReport struct {
	Verdict        string        `json:"verdict"` // "identical", "different"
	SyscallDiffs   []SyscallDiff `json:"syscall_differences"`
	DmesgDiffs     []DmesgDiff   `json:"dmesg_differences"`
	NoiseFiltered  int           `json:"noise_filtered"`
	TotalSyscallsA int           `json:"total_syscalls_a"`
	TotalSyscallsB int           `json:"total_syscalls_b"`
}

func Compare(a, b []normalize.NormalizedEvent, dmesgA, dmesgB []trace.DmesgEntry) DiffReport {
	report := DiffReport{
		TotalSyscallsA: len(a),
		TotalSyscallsB: len(b),
		SyscallDiffs:   []SyscallDiff{},
		DmesgDiffs:     []DmesgDiff{},
	}

	groupA := groupByOpKey(a)
	groupB := groupByOpKey(b)

	allKeys := map[string]bool{}
	for k := range groupA {
		allKeys[k] = true
	}
	for k := range groupB {
		allKeys[k] = true
	}

	sortedKeys := make([]string, 0, len(allKeys))
	for k := range allKeys {
		sortedKeys = append(sortedKeys, k)
	}
	sort.Strings(sortedKeys)

	for _, key := range sortedKeys {
		eventsA := groupA[key]
		eventsB := groupB[key]

		if len(eventsA) == 0 {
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

		// Count mismatches for the same OpKey are scheduling noise, not
		// behavioral changes. Only flag extras if the return/errno pattern
		// differs from the matched pairs.
		for i := minLen; i < len(eventsA); i++ {
			if hasContractDiff(eventsA[i], eventsB, minLen) {
				report.SyscallDiffs = append(report.SyscallDiffs, SyscallDiff{
					Type:    MissingOperation,
					Syscall: eventsA[i].Name,
					Args:    eventsA[i].Args,
					ReturnA: eventsA[i].Return,
					ErrnoA:  eventsA[i].Errno,
					OpKey:   key,
				})
			} else {
				report.NoiseFiltered++
			}
		}
		for i := minLen; i < len(eventsB); i++ {
			if hasContractDiff(eventsB[i], eventsA, minLen) {
				report.SyscallDiffs = append(report.SyscallDiffs, SyscallDiff{
					Type:    AddedOperation,
					Syscall: eventsB[i].Name,
					Args:    eventsB[i].Args,
					ReturnB: eventsB[i].Return,
					ErrnoB:  eventsB[i].Errno,
					OpKey:   key,
				})
			} else {
				report.NoiseFiltered++
			}
		}
	}

	// dmesg diff: count occurrences, not just presence
	countsA := map[string]int{}
	levelsA := map[string]string{}
	for _, e := range dmesgA {
		countsA[e.Message]++
		levelsA[e.Message] = e.Level
	}
	countsB := map[string]int{}
	levelsB := map[string]string{}
	for _, e := range dmesgB {
		countsB[e.Message]++
		levelsB[e.Message] = e.Level
	}

	allMsgs := map[string]bool{}
	for m := range countsA {
		allMsgs[m] = true
	}
	for m := range countsB {
		allMsgs[m] = true
	}

	sortedMsgs := make([]string, 0, len(allMsgs))
	for m := range allMsgs {
		sortedMsgs = append(sortedMsgs, m)
	}
	sort.Strings(sortedMsgs)

	for _, msg := range sortedMsgs {
		cA := countsA[msg]
		cB := countsB[msg]
		if cA == cB {
			continue
		}
		level := levelsA[msg]
		if level == "" {
			level = levelsB[msg]
		}
		side := "b_only"
		if cB == 0 {
			side = "a_only"
		} else if cA != 0 {
			side = "count_changed"
		}
		report.DmesgDiffs = append(report.DmesgDiffs, DmesgDiff{
			Type:    NewWarning,
			Message: msg,
			Level:   level,
			Side:    side,
			CountA:  cA,
			CountB:  cB,
		})
	}

	if len(report.SyscallDiffs) == 0 && len(report.DmesgDiffs) == 0 {
		report.Verdict = "identical"
	} else {
		report.Verdict = "different"
	}

	return report
}

// hasContractDiff checks if an extra event's return/errno differs from the
// pattern seen in the matched pairs on the other side.
func hasContractDiff(extra normalize.NormalizedEvent, otherSide []normalize.NormalizedEvent, matchedCount int) bool {
	if matchedCount == 0 {
		return true
	}
	for i := 0; i < matchedCount && i < len(otherSide); i++ {
		if extra.Return == otherSide[i].Return && extra.Errno == otherSide[i].Errno {
			return false
		}
	}
	return true
}

func groupByOpKey(events []normalize.NormalizedEvent) map[string][]normalize.NormalizedEvent {
	m := map[string][]normalize.NormalizedEvent{}
	for _, e := range events {
		if e.Signal != "" {
			continue
		}
		m[e.OpKey] = append(m[e.OpKey], e)
	}
	return m
}
