package trace

import (
	"strings"
	"testing"
)

func TestParseBasicLine(t *testing.T) {
	input := `1234  0.000001 openat(AT_FDCWD, "/etc/ld.so.cache", O_RDONLY|O_CLOEXEC) = 3
`
	events, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("got %d events, want 1", len(events))
	}
	e := events[0]
	if e.PID != 1234 {
		t.Errorf("PID = %d, want 1234", e.PID)
	}
	if e.Name != "openat" {
		t.Errorf("Name = %q, want openat", e.Name)
	}
	if e.Return != 3 {
		t.Errorf("Return = %d, want 3", e.Return)
	}
	if e.Errno != "" {
		t.Errorf("Errno = %q, want empty", e.Errno)
	}
}

func TestParseErrno(t *testing.T) {
	input := `5678  0.000002 openat(AT_FDCWD, "/nonexistent", O_RDONLY) = -1 ENOENT (No such file or directory)
`
	events, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("got %d events, want 1", len(events))
	}
	e := events[0]
	if e.Return != -1 {
		t.Errorf("Return = %d, want -1", e.Return)
	}
	if e.Errno != "ENOENT" {
		t.Errorf("Errno = %q, want ENOENT", e.Errno)
	}
}

func TestParseUnfinishedResumed(t *testing.T) {
	input := `100  0.000001 read(3,  <unfinished ...>
100  0.000002 <... read resumed>"hello", 512) = 5
`
	events, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("got %d events, want 1", len(events))
	}
	e := events[0]
	if e.Name != "read" {
		t.Errorf("Name = %q, want read", e.Name)
	}
	if e.Return != 5 {
		t.Errorf("Return = %d, want 5", e.Return)
	}
}

func TestParseSignal(t *testing.T) {
	input := `200  0.000003 --- SIGCHLD {si_signo=SIGCHLD, si_code=CLD_EXITED} ---
`
	events, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("got %d events, want 1", len(events))
	}
	if events[0].Signal != "SIGCHLD" {
		t.Errorf("Signal = %q, want SIGCHLD", events[0].Signal)
	}
}

func TestParseMultipleEvents(t *testing.T) {
	input := `100  0.000001 write(1, "hello", 5) = 5
100  0.000002 close(1) = 0
200  0.000003 read(0, "x", 1) = 1
`
	events, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 {
		t.Fatalf("got %d events, want 3", len(events))
	}
}

func TestParseArgsContainingReturnPattern(t *testing.T) {
	input := `1234  0.000001 write(1, "result) = 0\n", 13) = 13
`
	events, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("got %d events, want 1 (args containing ') = ' must not break parsing)", len(events))
	}
	e := events[0]
	if e.Name != "write" {
		t.Errorf("Name = %q, want write", e.Name)
	}
	if e.Return != 13 {
		t.Errorf("Return = %d, want 13", e.Return)
	}
	if e.Args != `1, "result) = 0\n", 13` {
		t.Errorf("Args = %q, want args with embedded ') = '", e.Args)
	}
}

func TestParseExitLine(t *testing.T) {
	input := `100  0.000001 write(1, "hi", 2) = 2
100  0.000002 +++ exited with 0 +++
`
	events, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("got %d events, want 1 (exit lines should be skipped)", len(events))
	}
}

func TestParsePaddedShortCall(t *testing.T) {
	events, err := Parse(strings.NewReader("219   unshare(CLONE_NEWUSER)            = 0\n219   close(9)                          = -1 EBADF (Bad file descriptor)\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("got %d events, want 2", len(events))
	}
	if events[0].Args != "CLONE_NEWUSER" || events[0].Return != 0 || events[1].Errno != "EBADF" {
		t.Errorf("events = %+v", events)
	}
}

func TestParseNotesAreNotErrnos(t *testing.T) {
	cases := []struct {
		line  string
		errno string
	}{
		{`1 poll([{fd=6, events=POLLIN}], 1, 10)    = 1 ([{fd=6, revents=POLLIN}])`, ""},
		{`1 poll([{fd=6, events=POLLIN}], 1, 10)    = 0 (Timeout)`, ""},
		{`1 pselect6(7, [6], NULL, NULL, NULL, NULL) = 1 (in [6])`, ""},
		{`1 fcntl(6, F_GETFL)                       = 0x8002 (flags O_RDWR|O_LARGEFILE)`, ""},
		{`1 close(9)                                = -1 EBADF (Bad file descriptor)`, "EBADF"},
		{`1 read(0, 0x1, 1)                         = ? ERESTARTSYS (To be restarted if SA_RESTART is set)`, "ERESTARTSYS"},
		// a number strace has no name for is still an error
		{`1 close(3)                                = -1 (errno 600)`, "(errno 600)"},
	}
	for _, tc := range cases {
		events, err := Parse(strings.NewReader(tc.line))
		if err != nil {
			t.Fatal(err)
		}
		if len(events) != 1 || events[0].Errno != tc.errno {
			t.Errorf("%s\n got %+v, want errno %q", tc.line, events, tc.errno)
		}
	}
}
