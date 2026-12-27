package vm

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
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

	absKernel, err := resolveAbs(kernelPath)
	if err != nil {
		return nil, fmt.Errorf("kernel: %w", err)
	}
	absWorkload, err := resolveAbs(workloadPath)
	if err != nil {
		return nil, fmt.Errorf("workload: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// vng boots the kernel, runs strace on the workload, dumps dmesg, and exits
	script := fmt.Sprintf(
		`strace -f -e trace=all -o /tmp/trace.log -- %s; ec=$?; dmesg > /tmp/dmesg.log; cat /tmp/trace.log; echo '%s'; cat /tmp/dmesg.log; exit $ec`,
		absWorkload, dmesgSeparator,
	)

	cmd := exec.CommandContext(ctx, "vng", "--run", script, "-k", absKernel)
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

	parts := bytes.SplitN(stdout.Bytes(), []byte(dmesgSeparator+"\n"), 2)
	traceData := parts[0]
	var dmesgData []byte
	if len(parts) > 1 {
		dmesgData = parts[1]
	}

	return &Result{
		TraceData: traceData,
		DmesgData: dmesgData,
		ExitCode:  exitCode,
	}, nil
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

func resolveAbs(path string) (string, error) {
	if strings.HasPrefix(path, "/") {
		return path, nil
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	full := wd + "/" + path
	if _, err := os.Stat(full); err != nil {
		return "", err
	}
	return full, nil
}
