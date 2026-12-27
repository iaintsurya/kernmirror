package normalize

import (
	"regexp"
	"sort"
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

func Normalize(events []trace.SyscallEvent) []NormalizedEvent {
	pidMap := map[int]int{}
	fdMap := map[int]map[int]int{} // per-pid fd remapping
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
		args := normalizeArgs(ev.Args, ev.PID, fdMap)

		n := NormalizedEvent{
			LogicalPID: lpid,
			Name:       ev.Name,
			Args:       args,
			Return:     ev.Return,
			Errno:      ev.Errno,
			OpKey:      ev.Name + "(" + args + ")",
		}
		out = append(out, n)

		// track fd mappings from successful open/openat
		if (ev.Name == "open" || ev.Name == "openat") && ev.Return >= 0 && ev.Errno == "" {
			trackFD(fdMap, ev.PID, ev.Return)
		}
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

func normalizeArgs(args string, pid int, fdMap map[int]map[int]int) string {
	// replace pointer addresses
	s := ptrRe.ReplaceAllString(args, "<ptr>")

	// replace fd numbers with logical fds
	if fds, ok := fdMap[pid]; ok {
		for realFD, logicalFD := range fds {
			realStr := strings.TrimSpace(toString(realFD))
			_ = logicalFD
			// only replace leading fd argument positions, not embedded numbers
			// this is a simplification — just replace pointers for now
			_ = realStr
		}
	}

	return s
}

func trackFD(fdMap map[int]map[int]int, pid, fd int) {
	if _, ok := fdMap[pid]; !ok {
		fdMap[pid] = map[int]int{}
	}
	fdMap[pid][fd] = len(fdMap[pid])
}

func toString(n int) string {
	return strings.TrimSpace(strings.Replace(string(rune('0'+n)), "\x00", "", -1))
}
