package trace

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

type SyscallEvent struct {
	PID       int
	Timestamp float64
	Name      string
	Args      string
	Return    int
	Errno     string
	Signal    string
}

// prefixRe matches PID + optional timestamp + syscall name at the start of a line
var prefixRe = regexp.MustCompile(`^(\d+)\s+(?:([0-9.]+)\s+)?(\w+)\(`)

// unfinished: 12345  [0.000001] read(3,  <unfinished ...>
var unfinishedRe = regexp.MustCompile(
	`^(\d+)\s+(?:([0-9.]+)\s+)?(\w+)\((.*)<unfinished \.\.\.>$`,
)

// resumed: 12345  [0.000001] <... read resumed>"data", 512) = 5
var resumedRe = regexp.MustCompile(
	`^(\d+)\s+(?:([0-9.]+)\s+)?<\.\.\.\s+(\w+)\s+resumed>(.*)$`,
)

// signal: 12345  [0.000001] --- SIGCHLD {si_signo=SIGCHLD, ...} ---
var signalRe = regexp.MustCompile(
	`^(\d+)\s+(?:([0-9.]+)\s+)?---\s+(\w+)\s+.*---$`,
)

// exit: 12345  [0.000001] +++ exited with 0 +++
var exitRe = regexp.MustCompile(
	`^(\d+)\s+(?:([0-9.]+)\s+)?\+\+\+\s+exited with (\d+)\s+\+\+\+$`,
)

// greedy, so it splits at the last ") = "; strace pads short calls with extra spaces before "="
var returnRe = regexp.MustCompile(`^(.*)\)\s+= (.*)$`)

// strace also puts notes after the return value, such as "(Timeout)" or "(flags O_RDWR)"
var errnoRe = regexp.MustCompile(`^\S+\s+(E[A-Z0-9]+\b|\(errno \d+\))`)

type pending struct {
	pid       int
	timestamp float64
	name      string
	args      string
}

func Parse(r io.Reader) ([]SyscallEvent, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	var events []SyscallEvent
	unfinished := map[int]*pending{}

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		if m := signalRe.FindStringSubmatch(line); m != nil {
			pid, _ := strconv.Atoi(m[1])
			ts, _ := parseOptionalTS(m[2])
			events = append(events, SyscallEvent{
				PID:       pid,
				Timestamp: ts,
				Signal:    m[3],
			})
			continue
		}

		if exitRe.MatchString(line) {
			continue
		}

		if m := unfinishedRe.FindStringSubmatch(line); m != nil {
			pid, _ := strconv.Atoi(m[1])
			ts, _ := parseOptionalTS(m[2])
			unfinished[pid] = &pending{
				pid:       pid,
				timestamp: ts,
				name:      m[3],
				args:      strings.TrimSpace(m[4]),
			}
			continue
		}

		if m := resumedRe.FindStringSubmatch(line); m != nil {
			pid, _ := strconv.Atoi(m[1])
			_ = m[2] // optional timestamp, unused (taken from unfinished)
			p, ok := unfinished[pid]
			if !ok {
				continue
			}
			delete(unfinished, pid)

			rest := m[4]
			fullArgs := p.args + rest

			ev, err := parseCompleted(pid, p.timestamp, p.name, fullArgs)
			if err != nil {
				continue
			}
			events = append(events, ev)
			continue
		}

		// Parse complete lines by splitting at the last ") = ",
		// so args containing ") = " don't break parsing.
		if m := prefixRe.FindStringSubmatch(line); m != nil {
			pid, _ := strconv.Atoi(m[1])
			ts, _ := parseOptionalTS(m[2])
			name := m[3]

			// strip the matched prefix to get "args...) = ret..."
			rest := line[len(m[0]):]
			ev, err := parseCompleted(pid, ts, name, rest)
			if err != nil {
				continue
			}
			events = append(events, ev)
			continue
		}
	}

	return events, scanner.Err()
}

func parseCompleted(pid int, ts float64, name, fullArgs string) (SyscallEvent, error) {
	m := returnRe.FindStringSubmatch(fullArgs)
	if m == nil {
		return SyscallEvent{}, fmt.Errorf("no return value found")
	}
	args, retPart := m[1], m[2]

	parts := strings.Fields(retPart)
	ret := 0
	errno := ""
	if len(parts) > 0 {
		ret = parseReturn(parts[0])
	}
	if em := errnoRe.FindStringSubmatch(retPart); em != nil {
		errno = em[1]
	}

	return SyscallEvent{
		PID:       pid,
		Timestamp: ts,
		Name:      name,
		Args:      args,
		Return:    ret,
		Errno:     errno,
	}, nil
}

func parseOptionalTS(s string) (float64, error) {
	if s == "" {
		return 0, nil
	}
	return strconv.ParseFloat(s, 64)
}

func parseReturn(s string) int {
	if s == "?" {
		return -1
	}
	if strings.HasPrefix(s, "0x") {
		v, _ := strconv.ParseInt(s, 0, 64)
		return int(v)
	}
	v, _ := strconv.Atoi(s)
	return v
}
