package vm

import (
	"bytes"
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

func TestDmesgSeparatorParsing(t *testing.T) {
	raw := []byte("trace line 1\ntrace line 2\n" + dmesgSeparator + "\ndmesg line 1\ndmesg line 2\n")
	parts := bytes.SplitN(raw, []byte(dmesgSeparator+"\n"), 2)
	if len(parts) != 2 {
		t.Fatalf("expected 2 parts, got %d", len(parts))
	}
	if string(parts[0]) != "trace line 1\ntrace line 2\n" {
		t.Errorf("trace = %q", parts[0])
	}
	if string(parts[1]) != "dmesg line 1\ndmesg line 2\n" {
		t.Errorf("dmesg = %q", parts[1])
	}
}

func TestDmesgSeparatorMissing(t *testing.T) {
	raw := []byte("trace only output\n")
	parts := bytes.SplitN(raw, []byte(dmesgSeparator+"\n"), 2)
	if len(parts) != 1 {
		t.Fatalf("expected 1 part when separator missing, got %d", len(parts))
	}
}
