package normalize

import (
	"regexp"
	"sort"
	"strconv"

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
		args := normalizeArgs(ev.Args)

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

// NormalizeDmesg strips timestamps and sorts by message for stable comparison.
func NormalizeDmesg(entries []trace.DmesgEntry) []trace.DmesgEntry {
	out := make([]trace.DmesgEntry, len(entries))
	copy(out, entries)
	for i := range out {
		out[i].Timestamp = 0
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Message < out[j].Message
	})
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

// fdRe matches a bare fd number at the start of args (first argument position)
var fdRe = regexp.MustCompile(`^(\d+),`)

func normalizeArgs(args string) string {
	s := ptrRe.ReplaceAllString(args, "<ptr>")

	// normalize leading fd arguments to <fd> so different fd numbers
	// from different boots don't cause false diffs
	if m := fdRe.FindStringSubmatch(s); m != nil {
		fd, err := strconv.Atoi(m[1])
		if err == nil && fd >= 3 { // 0,1,2 are stdin/stdout/stderr — keep them
			s = "<fd>" + s[len(m[1]):]
		}
	}

	return s
}
