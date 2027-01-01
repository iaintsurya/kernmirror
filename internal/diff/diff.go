package diff

import (
	"fmt"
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

type Severity int

const (
	SeverityHigh Severity = iota
	SeverityLow
)

func (s Severity) MarshalJSON() ([]byte, error) {
	switch s {
	case SeverityHigh:
		return []byte(`"high"`), nil
	default:
		return []byte(`"low"`), nil
	}
}

func (s *Severity) UnmarshalJSON(data []byte) error {
	if string(data) == `"high"` {
		*s = SeverityHigh
	} else {
		*s = SeverityLow
	}
	return nil
}

type SyscallDiff struct {
	Type     DiffType `json:"type"`
	Severity Severity `json:"severity"`
	Syscall  string   `json:"syscall"`
	Args     string   `json:"args"`
	ReturnA  int      `json:"return_a"`
	ReturnB  int      `json:"return_b"`
	ErrnoA   string   `json:"errno_a"`
	ErrnoB   string   `json:"errno_b"`
	OpKey    string   `json:"op_key"`
}

type DmesgDiff struct {
	Type    DiffType `json:"type"`
	Message string   `json:"message"`
	Level   string   `json:"level"`
	Side    string   `json:"side"`  // "a_only" or "b_only"
	CountA  int      `json:"count_a"`
	CountB  int      `json:"count_b"`
}

type DiffReport struct {
	Verdict        string        `json:"verdict"` // "identical", "different"
	Summary        string        `json:"summary,omitempty"`
	SyscallDiffs   []SyscallDiff `json:"syscall_differences"`
	DmesgDiffs     []DmesgDiff   `json:"dmesg_differences"`
	NoiseFiltered  int           `json:"noise_filtered"`
	TotalSyscallsA int           `json:"total_syscalls_a"`
	TotalSyscallsB int           `json:"total_syscalls_b"`
	ExitCodeA      int           `json:"exit_code_a"`
	ExitCodeB      int           `json:"exit_code_b"`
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

	// Pass 1: exact OpKey matching
	var unmatchedA, unmatchedB []normalize.NormalizedEvent

	for _, key := range sortedKeys {
		eventsA := groupA[key]
		eventsB := groupB[key]

		if len(eventsA) == 0 {
			unmatchedB = append(unmatchedB, eventsB...)
			continue
		}

		if len(eventsB) == 0 {
			unmatchedA = append(unmatchedA, eventsA...)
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
					Type:     ContractChange,
					Severity: SeverityHigh,
					Syscall:  ea.Name,
					Args:     ea.Args,
					ReturnA:  ea.Return,
					ReturnB:  eb.Return,
					ErrnoA:   ea.Errno,
					ErrnoB:   eb.Errno,
					OpKey:    key,
				})
			}
		}

		for i := minLen; i < len(eventsA); i++ {
			if hasContractDiff(eventsA[i], eventsB, minLen) {
				unmatchedA = append(unmatchedA, eventsA[i])
			} else {
				report.NoiseFiltered++
			}
		}
		for i := minLen; i < len(eventsB); i++ {
			if hasContractDiff(eventsB[i], eventsA, minLen) {
				unmatchedB = append(unmatchedB, eventsB[i])
			} else {
				report.NoiseFiltered++
			}
		}
	}

	// Pass 2: coarse matching by syscall name + return/errno.
	// If an unmatched event from A has a counterpart in B with the same
	// syscall name and same return/errno, the difference is structural
	// (different args like buffer sizes), not behavioral. Filter as noise.
	coarseB := groupBySyscall(unmatchedB)
	for _, ev := range unmatchedA {
		if absorb(ev, coarseB) {
			// Both sides had this syscall with same result — structural noise
			report.NoiseFiltered += 2
		} else {
			report.SyscallDiffs = append(report.SyscallDiffs, SyscallDiff{
				Type:     MissingOperation,
				Severity: classifySeverity(ev),
				Syscall:  ev.Name,
				Args:     ev.Args,
				ReturnA:  ev.Return,
				ErrnoA:   ev.Errno,
				OpKey:    ev.OpKey,
			})
		}
	}
	// Remaining unmatched B events (not absorbed by any A event)
	for _, events := range coarseB {
		for _, ev := range events {
			report.SyscallDiffs = append(report.SyscallDiffs, SyscallDiff{
				Type:     AddedOperation,
				Severity: classifySeverity(ev),
				Syscall:  ev.Name,
				Args:     ev.Args,
				ReturnB:  ev.Return,
				ErrnoB:   ev.Errno,
				OpKey:    ev.OpKey,
			})
		}
	}

	sort.Slice(report.SyscallDiffs, func(i, j int) bool {
		if report.SyscallDiffs[i].Severity != report.SyscallDiffs[j].Severity {
			return report.SyscallDiffs[i].Severity < report.SyscallDiffs[j].Severity
		}
		return report.SyscallDiffs[i].OpKey < report.SyscallDiffs[j].OpKey
	})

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
		// Info-level boot messages always differ between kernel versions.
		// Only report warn/error level dmesg differences.
		if level == "info" {
			report.NoiseFiltered++
			continue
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

	report.SetVerdict()
	return report
}

// SetVerdict works out the verdict and summary. Call it again after changing the report.
func (r *DiffReport) SetVerdict() {
	if len(r.SyscallDiffs) == 0 && len(r.DmesgDiffs) == 0 && r.ExitCodeA == r.ExitCodeB {
		r.Verdict = "identical"
		r.Summary = ""
		return
	}
	r.Verdict = "different"
	highCount := 0
	for _, d := range r.SyscallDiffs {
		if d.Severity == SeverityHigh {
			highCount++
		}
	}
	r.Summary = fmt.Sprintf("%d behavioral, %d structural, %d noise filtered, %d dmesg",
		highCount, len(r.SyscallDiffs)-highCount, r.NoiseFiltered, len(r.DmesgDiffs))
	if r.ExitCodeA != r.ExitCodeB {
		r.Summary += ", exit codes differ"
	}
}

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

// absorb tries to find an event in the other side's coarse group with the
// same syscall name and same return/errno pattern. If found, the difference
// is structural (args differ, e.g. buffer sizes) not behavioral.
func absorb(ev normalize.NormalizedEvent, coarse map[string][]normalize.NormalizedEvent) bool {
	others := coarse[ev.Name]
	for i, o := range others {
		if o.Return == ev.Return && o.Errno == ev.Errno {
			coarse[ev.Name] = append(others[:i], others[i+1:]...)
			return true
		}
	}
	return false
}

func groupBySyscall(events []normalize.NormalizedEvent) map[string][]normalize.NormalizedEvent {
	m := map[string][]normalize.NormalizedEvent{}
	for _, e := range events {
		m[e.Name] = append(m[e.Name], e)
	}
	return m
}

// classifySeverity: an unmatched event returning an error is more likely a
// real behavioral difference than one that succeeded.
func classifySeverity(ev normalize.NormalizedEvent) Severity {
	if ev.Errno != "" {
		return SeverityHigh
	}
	return SeverityLow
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
