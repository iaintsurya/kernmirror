package mcp

import (
	"context"
	"testing"
	"time"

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
