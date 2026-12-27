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
	Raw       string
}

// complete line: 12345  0.000001 openat(AT_FDCWD, "/etc/ld.so.cache", O_RDONLY|O_CLOEXEC) = 3
// or with errno: 12345  0.000001 openat(AT_FDCWD, "/foo", O_RDONLY) = -1 ENOENT (No such file or directory)
var lineRe = regexp.MustCompile(
	`^(\d+)\s+([0-9.]+)\s+(\w+)\((.*)\)\s+=\s+(-?\d+|0x[0-9a-f]+|\?)(.*)$`,
)

// unfinished: 12345  0.000001 read(3,  <unfinished ...>
var unfinishedRe = regexp.MustCompile(
	`^(\d+)\s+([0-9.]+)\s+(\w+)\((.*)<unfinished \.\.\.>$`,
)

// resumed: 12345  0.000001 <... read resumed>"data", 512) = 5
var resumedRe = regexp.MustCompile(
	`^(\d+)\s+([0-9.]+)\s+<\.\.\.\s+(\w+)\s+resumed>(.*)$`,
)

// signal: 12345  0.000001 --- SIGCHLD {si_signo=SIGCHLD, ...} ---
var signalRe = regexp.MustCompile(
	`^(\d+)\s+([0-9.]+)\s+---\s+(\w+)\s+.*---$`,
)

// exit: 12345  0.000001 +++ exited with 0 +++
var exitRe = regexp.MustCompile(
	`^(\d+)\s+([0-9.]+)\s+\+\+\+\s+exited with (\d+)\s+\+\+\+$`,
)

var errnoRe = regexp.MustCompile(`\s+(\w+)\s+\(.*\)$`)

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
	unfinished := map[int]*pending{} // pid -> pending

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		if m := signalRe.FindStringSubmatch(line); m != nil {
			pid, _ := strconv.Atoi(m[1])
			ts, _ := strconv.ParseFloat(m[2], 64)
			events = append(events, SyscallEvent{
				PID:       pid,
				Timestamp: ts,
				Signal:    m[3],
				Raw:       line,
			})
			continue
		}

		if exitRe.MatchString(line) {
			continue
		}

		if m := unfinishedRe.FindStringSubmatch(line); m != nil {
			pid, _ := strconv.Atoi(m[1])
			ts, _ := strconv.ParseFloat(m[2], 64)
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
			p, ok := unfinished[pid]
			if !ok {
				continue
			}
			delete(unfinished, pid)

			rest := m[4] // e.g. "data", 512) = 5
			fullArgs := p.args + rest

			// split on last ") = "
			ev, err := parseCompleted(pid, p.timestamp, p.name, fullArgs)
			if err != nil {
				continue
			}
			ev.Raw = line
			events = append(events, ev)
			continue
		}

		if m := lineRe.FindStringSubmatch(line); m != nil {
			pid, _ := strconv.Atoi(m[1])
			ts, _ := strconv.ParseFloat(m[2], 64)
			ret := parseReturn(m[5])
			errno := ""
			if em := errnoRe.FindStringSubmatch(m[6]); em != nil {
				errno = em[1]
			}
			events = append(events, SyscallEvent{
				PID:       pid,
				Timestamp: ts,
				Name:      m[3],
				Args:      m[4],
				Return:    ret,
				Errno:     errno,
				Raw:       line,
			})
			continue
		}
	}

	return events, scanner.Err()
}

func parseCompleted(pid int, ts float64, name, fullArgs string) (SyscallEvent, error) {
	// find last ") = " to split args from return
	idx := strings.LastIndex(fullArgs, ") = ")
	if idx < 0 {
		return SyscallEvent{}, fmt.Errorf("no return value found")
	}
	args := fullArgs[:idx]
	retPart := fullArgs[idx+4:] // after ") = "

	parts := strings.Fields(retPart)
	ret := 0
	errno := ""
	if len(parts) > 0 {
		ret = parseReturn(parts[0])
	}
	if len(parts) > 1 {
		errno = parts[1]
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
