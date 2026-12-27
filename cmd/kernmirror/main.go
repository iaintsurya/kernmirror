package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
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
	root.AddCommand(doctorCmd())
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

func doctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check that all prerequisites are available",
		RunE: func(cmd *cobra.Command, args []string) error {
			checks := []struct {
				name string
				fn   func() error
			}{
				{"KVM", checkKVM},
				{"virtme-ng (vng)", checkBinary("vng", "pip install virtme-ng")},
				{"strace", checkBinary("strace", "sudo pacman -S strace")},
			}
			allOK := true
			for _, c := range checks {
				if err := c.fn(); err != nil {
					fmt.Fprintf(os.Stderr, "FAIL  %s: %v\n", c.name, err)
					allOK = false
				} else {
					fmt.Fprintf(os.Stderr, "OK    %s\n", c.name)
				}
			}
			if !allOK {
				exitCode = 1
				fmt.Fprintln(os.Stderr, "\nSome prerequisites are missing.")
				return nil
			}
			fmt.Fprintln(os.Stderr, "\nAll prerequisites satisfied. Ready to compare kernels.")
			return nil
		},
	}
}

func checkKVM() error {
	info, err := os.Stat("/dev/kvm")
	if err != nil {
		return fmt.Errorf("/dev/kvm not found — enable KVM in BIOS and load kvm module")
	}
	if info.Mode()&0o006 == 0 {
		return fmt.Errorf("/dev/kvm exists but is not user-accessible — add yourself to the kvm group: sudo usermod -aG kvm $USER")
	}
	return nil
}

func checkBinary(name, installHint string) func() error {
	return func() error {
		path, err := exec.LookPath(name)
		if err != nil {
			return fmt.Errorf("not found on PATH — install with: %s", installHint)
		}
		fmt.Fprintf(os.Stderr, "       found: %s\n", path)
		return nil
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
