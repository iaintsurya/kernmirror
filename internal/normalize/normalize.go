package normalize

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/iaintsurya/kernmirror/internal/trace"
)

var ptrRe = regexp.MustCompile(`0x[0-9a-f]{6,}`)

type NormalizedEvent struct {
	LogicalPID int
	Name       string
	Args       string
	Return     int
	Errno      string
	Signal     string
	OpKey      string // syscall_name(normalized_args) for alignment
}

// syscalls where arguments beyond the first are also file descriptors
var multiFDSyscalls = map[string][]int{
	"dup2":            {0, 1},
	"dup3":            {0, 1},
	"sendfile":        {0, 1},
	"sendfile64":      {0, 1},
	"splice":          {0, 2},
	"tee":             {0, 1},
	"copy_file_range": {0, 2},
}

func Normalize(events []trace.SyscallEvent) []NormalizedEvent {
	pidMap := map[int]int{}
	nextPID := 0

	var out []NormalizedEvent

	for _, ev := range events {
		if ev.Signal != "" {
			lpid := mapPID(pidMap, ev.PID, &nextPID)
			out = append(out, NormalizedEvent{
				LogicalPID: lpid,
				Signal:     ev.Signal,
				OpKey:      "signal:" + ev.Signal,
			})
			continue
		}

		lpid := mapPID(pidMap, ev.PID, &nextPID)
		args := normalizeArgs(ev.Name, ev.Args)

		n := NormalizedEvent{
			LogicalPID: lpid,
			Name:       ev.Name,
			Args:       args,
			Return:     ev.Return,
			Errno:      ev.Errno,
			OpKey:      ev.Name + "(" + args + ")",
		}
		out = append(out, n)
	}

	return out
}

// NormalizeDmesg strips timestamps for stable comparison.
func NormalizeDmesg(entries []trace.DmesgEntry) []trace.DmesgEntry {
	out := make([]trace.DmesgEntry, len(entries))
	copy(out, entries)
	for i := range out {
		out[i].Timestamp = 0
	}
	return out
}

func mapPID(m map[int]int, pid int, next *int) int {
	if lp, ok := m[pid]; ok {
		return lp
	}
	lp := *next
	m[pid] = lp
	*next++
	return lp
}

func normalizeArgs(syscall, args string) string {
	s := ptrRe.ReplaceAllString(args, "<ptr>")

	fdPositions, isMultiFD := multiFDSyscalls[syscall]
	if isMultiFD {
		s = normalizeFDPositions(s, fdPositions)
	} else {
		s = normalizeFDFirst(s)
	}

	return s
}

// normalizeFDFirst normalizes only the first arg if it's an fd >= 3.
func normalizeFDFirst(s string) string {
	comma := strings.Index(s, ",")
	var first string
	if comma >= 0 {
		first = strings.TrimSpace(s[:comma])
	} else {
		first = strings.TrimSpace(s)
	}
	fd, err := strconv.Atoi(first)
	if err != nil || fd < 3 {
		return s
	}
	if comma >= 0 {
		return "<fd>" + s[len(first):]
	}
	return "<fd>"
}

// normalizeFDPositions normalizes specific comma-separated argument positions.
func normalizeFDPositions(s string, positions []int) string {
	parts := splitArgs(s)
	posSet := map[int]bool{}
	for _, p := range positions {
		posSet[p] = true
	}
	for i := range parts {
		if !posSet[i] {
			continue
		}
		trimmed := strings.TrimSpace(parts[i])
		fd, err := strconv.Atoi(trimmed)
		if err != nil || fd < 3 {
			continue
		}
		// preserve leading whitespace
		leading := parts[i][:len(parts[i])-len(strings.TrimLeft(parts[i], " \t"))]
		parts[i] = leading + "<fd>"
	}
	return strings.Join(parts, ",")
}

// splitArgs splits on commas but respects parentheses and quotes.
func splitArgs(s string) []string {
	var parts []string
	depth := 0
	inQuote := false
	start := 0
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '"' && (i == 0 || s[i-1] != '\\'):
			inQuote = !inQuote
		case inQuote:
			continue
		case s[i] == '(' || s[i] == '{':
			depth++
		case s[i] == ')' || s[i] == '}':
			depth--
		case s[i] == ',' && depth == 0:
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	parts = append(parts, s[start:])
	return parts
}
