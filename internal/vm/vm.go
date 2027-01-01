package vm

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const dmesgSeparator = "---KERNMIRROR_DMESG---"

type Result struct {
	TraceData []byte
	DmesgData []byte
	ExitCode  int
}

func Boot(ctx context.Context, kernelPath, workloadPath string, timeout time.Duration) (*Result, error) {
	if err := checkPrereqs(); err != nil {
		return nil, err
	}

	absKernel, err := filepath.Abs(kernelPath)
	if err != nil {
		return nil, fmt.Errorf("kernel path: %w", err)
	}
	if _, err := os.Stat(absKernel); err != nil {
		return nil, fmt.Errorf("kernel: %w", err)
	}

	absWorkload, err := filepath.Abs(workloadPath)
	if err != nil {
		return nil, fmt.Errorf("workload path: %w", err)
	}
	if _, err := os.Stat(absWorkload); err != nil {
		return nil, fmt.Errorf("workload: %w", err)
	}

	launcher, err := launcherFor(absWorkload)
	if err != nil {
		return nil, fmt.Errorf("workload: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// vng --run <kernel> boots the kernel; --exec <cmd> runs a command inside and exits
	script := fmt.Sprintf(
		`strace -f -e trace=all -o /tmp/trace.log -- %s%s; ec=$?; dmesg > /tmp/dmesg.log; cat /tmp/trace.log; echo '%s'; cat /tmp/dmesg.log; exit $ec`,
		launcher, shellQuote(absWorkload), dmesgSeparator,
	)

	cmd := exec.CommandContext(ctx, "vng", "--run", absKernel, "--exec", script)
	// vng starts QEMU as a child, so stop the whole process group or the VM outlives the timeout
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	exitCode := 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		exitCode = exitErr.ExitCode()
	} else if err != nil {
		return nil, fmt.Errorf("vng: %w\nstderr: %s", err, stderr.String())
	}

	traceData, dmesgData, finished := splitOutput(stdout.Bytes())
	if !finished {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("workload did not finish within %s", timeout)
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("VM stopped before the workload finished (vng exit code %d)\nstderr: %s", exitCode, stderr.String())
	}

	return &Result{
		TraceData: traceData,
		DmesgData: dmesgData,
		ExitCode:  exitCode,
	}, nil
}

// shellQuote makes s one literal word for the shell in the VM, even with $ or quotes in it.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// launcherFor returns what to put before the workload path. Executables run directly,
// so binaries work and a script gets the interpreter it names; the rest goes through sh.
func launcherFor(workload string) (string, error) {
	f, err := os.Open(workload)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", fmt.Errorf("%s is a directory", workload)
	}
	magic := make([]byte, 4)
	n, err := io.ReadFull(f, magic)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return "", err
	}
	head := string(magic[:n])
	if info.Mode()&0o111 != 0 && (strings.HasPrefix(head, "#!") || head == "\x7fELF") {
		return "", nil
	}
	return "sh ", nil
}

// splitOutput separates the trace from dmesg. The separator is printed after the
// workload ends, so without it the VM failed to boot, crashed or timed out.
func splitOutput(stdout []byte) (traceData, dmesgData []byte, finished bool) {
	return bytes.Cut(stdout, []byte(dmesgSeparator+"\n"))
}

func checkPrereqs() error {
	if _, err := os.Stat("/dev/kvm"); err != nil {
		return fmt.Errorf("/dev/kvm not available: %w (is KVM enabled?)", err)
	}
	if _, err := exec.LookPath("vng"); err != nil {
		return fmt.Errorf("vng not found: %w (install virtme-ng: pip install virtme-ng)", err)
	}
	if _, err := exec.LookPath("strace"); err != nil {
		return fmt.Errorf("strace not found: %w", err)
	}
	return nil
}
