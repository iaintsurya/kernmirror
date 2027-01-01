package vm

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestBootRejectsNonexistentKernel(t *testing.T) {
	_, err := Boot(context.Background(), "/nonexistent/vmlinuz", "/bin/true", 10*time.Second)
	if err == nil {
		t.Fatal("expected error for nonexistent kernel")
	}
}

func TestBootRejectsNonexistentWorkload(t *testing.T) {
	// Use /dev/null as a "kernel" that exists (we won't boot it)
	_, err := Boot(context.Background(), "/dev/null", "/nonexistent/workload.sh", 10*time.Second)
	if err == nil {
		t.Fatal("expected error for nonexistent workload")
	}
}

func TestSplitOutputNeedsTheSeparator(t *testing.T) {
	traceData, dmesgData, finished := splitOutput([]byte("trace\n" + dmesgSeparator + "\ndmesg\n"))
	if !finished || string(traceData) != "trace\n" || string(dmesgData) != "dmesg\n" {
		t.Errorf("got %q, %q, %v", traceData, dmesgData, finished)
	}
	for _, out := range []string{"", "half a trace\n"} {
		if _, _, finished := splitOutput([]byte(out)); finished {
			t.Errorf("output %q counted as finished", out)
		}
	}
}

func TestLauncherFor(t *testing.T) {
	cases := []struct {
		name, content string
		mode          os.FileMode
		want          string
	}{
		{"binary", "\x7fELF\x02\x01", 0o755, ""},
		{"bash script", "#!/bin/bash\n", 0o755, ""},
		{"script without the executable bit", "#!/bin/sh\n", 0o644, "sh "},
		{"script without an interpreter line", "ls\n", 0o755, "sh "},
		{"empty", "", 0o755, "sh "},
	}
	for _, tc := range cases {
		path := filepath.Join(t.TempDir(), "w")
		if err := os.WriteFile(path, []byte(tc.content), tc.mode); err != nil {
			t.Fatal(err)
		}
		if got, err := launcherFor(path); err != nil || got != tc.want {
			t.Errorf("%s: got %q, %v, want %q", tc.name, got, err, tc.want)
		}
	}
}

func TestShellQuote(t *testing.T) {
	for _, s := range []string{"/a/plain", "/a/$HOME b", "/a/it's", "/a/`id`\\"} {
		out, err := exec.Command("sh", "-c", "printf %s "+shellQuote(s)).Output()
		if err != nil || string(out) != s {
			t.Errorf("%q came back as %q, %v", s, out, err)
		}
	}
}
