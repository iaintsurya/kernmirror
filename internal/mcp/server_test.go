package mcp

import (
	"context"
	"testing"
	"time"

	"github.com/iaintsurya/kernmirror/internal/trace"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestHandleCompareMissingFields(t *testing.T) {
	cases := []struct {
		name  string
		input compareInput
	}{
		{"missing kernel_a", compareInput{KernelB: "b", Workload: "w"}},
		{"missing kernel_b", compareInput{KernelA: "a", Workload: "w"}},
		{"missing workload", compareInput{KernelA: "a", KernelB: "b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := handleCompare(context.Background(), &mcp.CallToolRequest{}, tc.input)
			if err == nil {
				t.Error("expected error for missing required field")
			}
		})
	}
}

func TestHandleCompareNonexistentPaths(t *testing.T) {
	input := compareInput{
		KernelA:  "/nonexistent/vmlinuz-a",
		KernelB:  "/nonexistent/vmlinuz-b",
		Workload: "/nonexistent/workload.sh",
	}
	result, _, err := handleCompare(context.Background(), &mcp.CallToolRequest{}, input)
	if err != nil {
		t.Fatalf("unexpected Go error: %v", err)
	}
	if result == nil || !result.IsError {
		t.Error("expected IsError result for nonexistent paths")
	}
}

func TestTimeoutConversion(t *testing.T) {
	timeout := 0.5
	d := time.Duration(timeout * float64(time.Second))
	if d != 500*time.Millisecond {
		t.Errorf("0.5s timeout = %v, want 500ms", d)
	}
}

func TestHandleTraceMissingFields(t *testing.T) {
	for _, input := range []traceInput{{Workload: "w"}, {Kernel: "k"}} {
		if _, _, err := handleTrace(context.Background(), &mcp.CallToolRequest{}, input); err == nil {
			t.Errorf("expected error for %+v", input)
		}
	}
}

func TestHandleTraceNonexistentPaths(t *testing.T) {
	input := traceInput{Kernel: "/nonexistent/vmlinuz", Workload: "/nonexistent/workload.sh"}
	result, _, err := handleTrace(context.Background(), &mcp.CallToolRequest{}, input)
	if err != nil {
		t.Fatalf("unexpected Go error: %v", err)
	}
	if result == nil || !result.IsError {
		t.Error("expected IsError result for nonexistent paths")
	}
}

func TestFilterTrace(t *testing.T) {
	events := []trace.SyscallEvent{{Name: "openat", Return: 3}, {Name: "bpf", Return: -1, Errno: "EPERM"}, {Signal: "SIGCHLD"}}
	got := filterTrace(1, events, []string{"bpf"})
	if got.ExitCode != 1 || len(got.Events) != 1 || got.Events[0].Errno != "EPERM" {
		t.Errorf("filtered = %+v", got)
	}
	if all := filterTrace(0, events, nil); len(all.Events) != 2 {
		t.Errorf("unfiltered kept %d events, want 2", len(all.Events))
	}
}
