package normalize

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/iaintsurya/kernmirror/internal/trace"
)

var ptrRe = regexp.MustCompile(`0x[0-9a-f]{6,}`)

// syscalls whose return values are nondeterministic (PIDs, addresses, byte counts, etc.)
var nondeterministicReturnSyscalls = map[string]bool{
	"clone":         true,
	"clone3":        true,
	"fork":          true,
	"vfork":         true,
	"wait4":         true,
	"getpid":        true,
	"getppid":       true,
	"getpgrp":       true,
	"getpgid":       true,
	"getsid":        true,
	"gettid":        true,
	"setsid":        true,
	"waitpid":       true,
	"mmap":          true,
	"mremap":        true,
	"brk":           true,
	"sbrk":          true,
	"read":          true,
	"write":         true,
	"pread64":       true,
	"pwrite64":      true,
	"getrandom":     true,
	"openat":        true,
	"open":          true,
	"socket":        true,
	"accept":        true,
	"accept4":       true,
	"dup":           true,
	"pipe2":         true,
	"epoll_create1": true,
}

// syscalls whose args contain nondeterministic data (random bytes, buffers, system state)
var nondeterministicArgsSyscalls = map[string]bool{
	"getrandom": true,
	"read":      true,
	"write":     true,
	"pread64":   true,
	"pwrite64":  true,
	"sysinfo":   true,
	"getrusage": true,
	"recvmsg":   true,
	"recvfrom":  true,
	"sendmsg":   true,
	"sendto":    true,
}

// syscalls whose args contain timestamps or other per-boot varying values
var timeArgsSyscalls = map[string]bool{
	"gettimeofday":    true,
	"clock_gettime":   true,
	"clock_getres":    true,
	"clock_nanosleep": true,
	"nanosleep":       true,
	"time":            true,
}

// syscalls that vary in count per boot due to scheduling
var skipCountSyscalls = map[string]bool{
	"set_robust_list":   true,
	"set_tid_address":   true,
	"rseq":              true,
	"arch_prctl":        true,
	"futex":             true,
	"sched_getaffinity": true,
}

var escapedBytesRe = regexp.MustCompile(`"(?:\\x[0-9a-f]{2}|\\[0-9]{1,3})+"`)
var largeDec = regexp.MustCompile(`\b1[3-4]\d{13,}\b`)
var structValRe = regexp.MustCompile(`\{[^}]*\}`)

// matches temp paths: /tmp/tmp.XXX, /tmp/tmpXXX, /tmp/XXX (6+ random alphanum with optional underscores)
var tmpPathRe = regexp.MustCompile(`/tmp/(?:tmp[.A-Za-z0-9_]+|[a-z0-9_]{6,})`)

// only match strace truncated buffer output: "content"...
var quotedStrRe = regexp.MustCompile(`"[^"]*"\.\.\.'?`)
var bufLenRe = regexp.MustCompile(`"<buf>", \d+`)
var rlimitRe = regexp.MustCompile(`rlim_cur=\d+, rlim_max=\d+`)
var tvRe = regexp.MustCompile(`tv_sec=\d+, tv_usec=\d+`)
var nlPidRe = regexp.MustCompile(`nl_pid=-?\d+`)
var tsRe = regexp.MustCompile(`tv_sec=\d+, tv_nsec=\d+`)

// dmesg patterns that contain per-boot variable data — normalize to stable form
var dmesgNoisePats = []*regexp.Regexp{
	regexp.MustCompile(`Memory: \d+K/\d+K available \(\d+K kernel code, \d+K rwdata, \d+K rodata, \d+K init, \d+K bss, \d+K reserved, \d+K cma-reserved\)`),
	regexp.MustCompile(`audit: type=\d+ audit\([0-9.]+:\d+\):`),
	regexp.MustCompile(`clocksource: CPU\d+\s+\d+ < CPU\d+\s+\d+ \(cycles\)`),
	regexp.MustCompile(`kvm-clock: using sched offset of \d+ cycles`),
	regexp.MustCompile(`random: crng init done`),
	regexp.MustCompile(`tsc: Refined TSC clocksource calibration: \d+\.\d+ MHz`),
	regexp.MustCompile(`clocksource: Marking .* unstable`),
	regexp.MustCompile(`clocksource: Watchdog .* timed out`),
	regexp.MustCompile(`tsc: Marking TSC unstable`),
}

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

		if skipCountSyscalls[ev.Name] {
			continue
		}

		lpid := mapPID(pidMap, ev.PID, &nextPID)
		args := normalizeArgs(ev.Name, ev.Args)
		ret := ev.Return

		if nondeterministicReturnSyscalls[ev.Name] && ev.Errno == "" {
			ret = 0
		}

		// normalize large decimal addresses in return (mmap returns as decimal)
		args = largeDec.ReplaceAllString(args, "<addr>")
		args = nlPidRe.ReplaceAllString(args, "nl_pid=<pid>")

		n := NormalizedEvent{
			LogicalPID: lpid,
			Name:       ev.Name,
			Args:       args,
			Return:     ret,
			Errno:      ev.Errno,
			OpKey:      ev.Name + "(" + args + ")",
		}
		out = append(out, n)
	}

	return out
}

// NormalizeDmesg strips timestamps and filters per-boot noise for stable comparison.
func NormalizeDmesg(entries []trace.DmesgEntry) []trace.DmesgEntry {
	var out []trace.DmesgEntry
	for _, e := range entries {
		e.Timestamp = 0
		if isDmesgNoise(e.Message) {
			continue
		}
		out = append(out, e)
	}
	return out
}

func isDmesgNoise(msg string) bool {
	for _, pat := range dmesgNoisePats {
		if pat.MatchString(msg) {
			return true
		}
	}
	return false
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
	s = tmpPathRe.ReplaceAllString(s, "/tmp/<tmpfile>")
	s = rlimitRe.ReplaceAllString(s, "rlim_cur=<n>, rlim_max=<n>")
	s = tvRe.ReplaceAllString(s, "tv_sec=<t>, tv_usec=<t>")
	s = tsRe.ReplaceAllString(s, "tv_sec=<t>, tv_nsec=<t>")

	if nondeterministicArgsSyscalls[syscall] {
		s = escapedBytesRe.ReplaceAllString(s, `"<data>"`)
		s = structValRe.ReplaceAllString(s, "<struct>")
		s = quotedStrRe.ReplaceAllString(s, `"<buf>"`)
		s = bufLenRe.ReplaceAllString(s, `"<buf>", <len>`)
	}

	if timeArgsSyscalls[syscall] {
		s = structValRe.ReplaceAllString(s, "<time>")
	}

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
		case s[i] == '(' || s[i] == '{' || s[i] == '[':
			depth++
		case s[i] == ')' || s[i] == '}' || s[i] == ']':
			depth--
		case s[i] == ',' && depth == 0:
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	parts = append(parts, s[start:])
	return parts
}
