package vm

import (
	"context"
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
