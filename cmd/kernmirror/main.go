package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/iaintsurya/kernmirror/internal/compare"
	mcpserver "github.com/iaintsurya/kernmirror/internal/mcp"
	"github.com/iaintsurya/kernmirror/internal/report"
	"github.com/spf13/cobra"
)

var version = "dev"

var exitCode int

func main() {
	root := &cobra.Command{
		Use:   "kernmirror",
		Short: "Differential syscall oracle for Linux kernels",
		Long:  "Boot two Linux kernels, run the same workload, and diff their syscall behavior.",
	}

	root.AddCommand(compareCmd())
	root.AddCommand(mcpCmd())
	root.AddCommand(versionCmd())

	if err := root.Execute(); err != nil {
		os.Exit(2)
	}
	if exitCode != 0 {
		os.Exit(exitCode)
	}
}

func compareCmd() *cobra.Command {
	var (
		kernelA       string
		kernelB       string
		workload      string
		format        string
		allowlistPath string
		timeout       int
	)

	cmd := &cobra.Command{
		Use:   "compare",
		Short: "Compare syscall behavior between two kernels",
		RunE: func(cmd *cobra.Command, args []string) error {
			if kernelA == "" || kernelB == "" || workload == "" {
				return fmt.Errorf("--kernel-a, --kernel-b, and --workload are required")
			}

			r, err := compare.Run(context.Background(), compare.Options{
				KernelA:       kernelA,
				KernelB:       kernelB,
				Workload:      workload,
				AllowlistPath: allowlistPath,
				Timeout:       time.Duration(timeout) * time.Second,
			})
			if err != nil {
				return err
			}

			switch format {
			case "json":
				if err := report.WriteJSON(os.Stdout, r); err != nil {
					return err
				}
			default:
				report.WriteText(os.Stderr, r)
			}

			exitCode = report.ExitCode(r)
			return nil
		},
	}

	cmd.Flags().StringVar(&kernelA, "kernel-a", "", "Path to first kernel image")
	cmd.Flags().StringVar(&kernelB, "kernel-b", "", "Path to second kernel image")
	cmd.Flags().StringVar(&workload, "workload", "", "Path to workload script")
	cmd.Flags().StringVar(&format, "format", "text", "Output format: text or json")
	cmd.Flags().StringVar(&allowlistPath, "allowlist", "", "Path to YAML allowlist file")
	cmd.Flags().IntVar(&timeout, "timeout", 120, "Timeout per VM in seconds")

	return cmd
}

func mcpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Start MCP server on stdio",
		RunE: func(cmd *cobra.Command, args []string) error {
			return mcpserver.Run()
		},
	}
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("kernmirror", version)
		},
	}
}
