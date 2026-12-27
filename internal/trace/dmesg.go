package trace

import (
	"bufio"
	"io"
	"regexp"
	"strconv"
	"strings"
)

type DmesgEntry struct {
	Timestamp float64
	Level     string
	Message   string
}

// [    1.234567] some message
var dmesgRe = regexp.MustCompile(`^\[\s*([0-9.]+)\]\s+(.*)$`)

// kernel log levels in dmesg
var levelPrefixes = []struct {
	prefix string
	level  string
}{
	{"WARNING:", "warn"},
	{"BUG:", "error"},
	{"ERROR:", "error"},
	{"Call Trace:", "error"},
	{"INFO:", "info"},
}

func ParseDmesg(r io.Reader) ([]DmesgEntry, error) {
	scanner := bufio.NewScanner(r)
	var entries []DmesgEntry

	for scanner.Scan() {
		line := scanner.Text()
		m := dmesgRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}

		ts, _ := strconv.ParseFloat(m[1], 64)
		msg := m[2]
		level := classifyLevel(msg)

		entries = append(entries, DmesgEntry{
			Timestamp: ts,
			Level:     level,
			Message:   msg,
		})
	}

	return entries, scanner.Err()
}

func classifyLevel(msg string) string {
	upper := strings.ToUpper(msg)
	for _, lp := range levelPrefixes {
		if strings.HasPrefix(upper, lp.prefix) {
			return lp.level
		}
	}
	return "info"
}
