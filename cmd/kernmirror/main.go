package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/iaintsurya/kernmirror/internal/compare"
	mcpserver "github.com/iaintsurya/kernmirror/internal/mcp"
	"github.com/iaintsurya/kernmirror/internal/report"
	"github.com/spf13/cobra"
)

var version = "dev"

func getVersion() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "(devel)" && info.Main.Version != "" {
		return info.Main.Version
	}
	return version
}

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
		verbose       bool
	)

	cmd := &cobra.Command{
		Use:   "compare",
		Short: "Compare syscall behavior between two kernels",
		RunE: func(cmd *cobra.Command, args []string) error {
			if kernelA == "" || kernelB == "" || workload == "" {
				return fmt.Errorf("--kernel-a, --kernel-b, and --workload are required")
			}

			if verbose {
				fmt.Fprintf(os.Stderr, "kernmirror %s\n", getVersion())
				fmt.Fprintf(os.Stderr, "Kernel A: %s\n", kernelA)
				fmt.Fprintf(os.Stderr, "Kernel B: %s\n", kernelB)
				fmt.Fprintf(os.Stderr, "Workload: %s\n", workload)
				fmt.Fprintf(os.Stderr, "Timeout:  %ds per VM\n", timeout)
				fmt.Fprintf(os.Stderr, "Booting VMs...\n")
			}

			// the VMs run in their own process groups, so Ctrl-C has to be passed on
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			r, err := compare.Run(ctx, compare.Options{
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
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Print progress to stderr")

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
				fn   func() (*checkResult, error)
			}{
				{"KVM", func() (*checkResult, error) { return checkKVM("/dev/kvm") }},
				{"QEMU", checkBinaryVersion("qemu-system-x86_64", "--version", "sudo pacman -S qemu-full")},
				{"virtme-ng (vng)", checkBinaryVersion("vng", "--version", "pipx install virtme-ng")},
				{"strace", checkBinaryVersion("strace", "-V", "sudo pacman -S strace")},
				{"busybox", checkBinaryVersion("busybox", "--help", "sudo pacman -S busybox")},
			}
			allOK := true
			for _, c := range checks {
				r, err := c.fn()
				if err != nil {
					fmt.Fprintf(os.Stderr, "FAIL  %s: %v\n", c.name, err)
					allOK = false
				} else {
					fmt.Fprintf(os.Stderr, "OK    %s\n", c.name)
					fmt.Fprintf(os.Stderr, "       %s\n", r.detail)
				}
			}
			if !allOK {
				exitCode = 1
				fmt.Fprintln(os.Stderr, "\nSome prerequisites are missing. Install them and try again.")
				return nil
			}
			fmt.Fprintln(os.Stderr, "\nAll prerequisites satisfied. Ready to compare kernels.")
			return nil
		},
	}
}

type checkResult struct {
	detail string
}

func checkKVM(path string) (*checkResult, error) {
	// open it the way QEMU does: mode bits alone miss access through the kvm group or an ACL
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("/dev/kvm not found — enable KVM in BIOS and load kvm module")
	}
	if os.IsPermission(err) {
		return nil, fmt.Errorf("/dev/kvm exists but is not user-accessible — add yourself to the kvm group: sudo usermod -aG kvm $USER")
	}
	if err != nil {
		return nil, err
	}
	f.Close()
	return &checkResult{detail: "/dev/kvm accessible"}, nil
}

func checkBinaryVersion(name, versionFlag, installHint string) func() (*checkResult, error) {
	return func() (*checkResult, error) {
		path, err := exec.LookPath(name)
		if err != nil {
			return nil, fmt.Errorf("not found on PATH — install with: %s", installHint)
		}
		out, _ := exec.Command(path, versionFlag).CombinedOutput()
		ver := firstLine(string(out))
		if ver != "" {
			return &checkResult{detail: fmt.Sprintf("%s (%s)", path, ver)}, nil
		}
		return &checkResult{detail: path}, nil
	}
}

func firstLine(s string) string {
	for i, c := range s {
		if c == '\n' {
			return s[:i]
		}
	}
	if len(s) > 80 {
		return s[:80]
	}
	return s
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("kernmirror", getVersion())
		},
	}
}
