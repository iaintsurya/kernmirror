package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime/debug"
	"time"

	"github.com/iaintsurya/kernmirror/internal/compare"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type compareInput struct {
	KernelA   string  `json:"kernel_a"`
	KernelB   string  `json:"kernel_b"`
	Workload  string  `json:"workload"`
	Allowlist string  `json:"allowlist,omitempty"`
	Timeout   float64 `json:"timeout,omitempty"`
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
