package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"runtime/debug"
	"slices"
	"time"

	"github.com/iaintsurya/kernmirror/internal/compare"
	"github.com/iaintsurya/kernmirror/internal/trace"
	"github.com/iaintsurya/kernmirror/internal/vm"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type compareInput struct {
	KernelA   string  `json:"kernel_a"`
	KernelB   string  `json:"kernel_b"`
	Workload  string  `json:"workload"`
	Allowlist string  `json:"allowlist,omitempty"`
	Timeout   float64 `json:"timeout,omitempty"`
}

type traceInput struct {
	Kernel   string   `json:"kernel"`
	Workload string   `json:"workload"`
	Syscalls []string `json:"syscalls,omitempty" jsonschema:"only return these syscalls; empty returns all"`
	Timeout  float64  `json:"timeout,omitempty"`
}

type traceEvent struct {
	Syscall string `json:"syscall"`
	Args    string `json:"args"`
	Return  int    `json:"return"`
	Errno   string `json:"errno,omitempty"`
}

type traceOutput struct {
	ExitCode int          `json:"exit_code"`
	Events   []traceEvent `json:"events"`
}

func mcpVersion() string {
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "dev"
}

func Run() error {
	s := mcp.NewServer(&mcp.Implementation{
		Name:    "kernmirror",
		Version: mcpVersion(),
	}, nil)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "compare_kernels",
		Description: "Boot two Linux kernels via virtme-ng, run the same workload against both, and return a structured diff of syscall traces and dmesg output.",
	}, handleCompare)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "trace_kernel",
		Description: "Boot one Linux kernel via virtme-ng, run a workload, and return its exit code and syscall trace.",
	}, handleTrace)

	return s.Run(context.Background(), &mcp.StdioTransport{})
}

func handleCompare(ctx context.Context, req *mcp.CallToolRequest, input compareInput) (*mcp.CallToolResult, any, error) {
	if input.KernelA == "" || input.KernelB == "" || input.Workload == "" {
		return nil, nil, fmt.Errorf("kernel_a, kernel_b, and workload are required")
	}

	timeout := 120.0
	if input.Timeout > 0 {
		timeout = input.Timeout
	}

	report, err := compare.Run(ctx, compare.Options{
		KernelA:       input.KernelA,
		KernelB:       input.KernelB,
		Workload:      input.Workload,
		AllowlistPath: input.Allowlist,
		Timeout:       time.Duration(timeout * float64(time.Second)),
	})
	if err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil, nil
	}

	data, _ := json.MarshalIndent(report, "", "  ")
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}}, nil, nil
}

func handleTrace(ctx context.Context, req *mcp.CallToolRequest, input traceInput) (*mcp.CallToolResult, any, error) {
	if input.Kernel == "" || input.Workload == "" {
		return nil, nil, fmt.Errorf("kernel and workload are required")
	}

	timeout := 120.0
	if input.Timeout > 0 {
		timeout = input.Timeout
	}

	result, err := vm.Boot(ctx, input.Kernel, input.Workload, time.Duration(timeout*float64(time.Second)))
	if err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil, nil
	}
	parsed, err := trace.Parse(bytes.NewReader(result.TraceData))
	if err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil, nil
	}
	// a VM that never ran the workload must not look like a clean result
	if len(parsed) == 0 {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: "empty trace: the VM did not run the workload"}}}, nil, nil
	}

	data, _ := json.MarshalIndent(filterTrace(result.ExitCode, parsed, input.Syscalls), "", "  ")
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}}, nil, nil
}

func filterTrace(exitCode int, parsed []trace.SyscallEvent, syscalls []string) traceOutput {
	out := traceOutput{ExitCode: exitCode, Events: []traceEvent{}}
	for _, e := range parsed {
		if e.Name == "" || (len(syscalls) > 0 && !slices.Contains(syscalls, e.Name)) {
			continue
		}
		out.Events = append(out.Events, traceEvent{e.Name, e.Args, e.Return, e.Errno})
	}
	return out
}
