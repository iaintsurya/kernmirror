package compare

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/iaintsurya/kernmirror/internal/allowlist"
	"github.com/iaintsurya/kernmirror/internal/diff"
	"github.com/iaintsurya/kernmirror/internal/normalize"
	"github.com/iaintsurya/kernmirror/internal/trace"
	"github.com/iaintsurya/kernmirror/internal/vm"
)

type Options struct {
	KernelA       string
	KernelB       string
	Workload      string
	AllowlistPath string
	Timeout       time.Duration
}

func Run(ctx context.Context, opts Options) (diff.DiffReport, error) {
	// boot both VMs in parallel
	type vmResult struct {
		result *vm.Result
		err    error
	}

	var wg sync.WaitGroup
	chA := make(chan vmResult, 1)
	chB := make(chan vmResult, 1)

	wg.Add(2)
	go func() {
		defer wg.Done()
		r, err := vm.Boot(ctx, opts.KernelA, opts.Workload, opts.Timeout)
		chA <- vmResult{r, err}
	}()
	go func() {
		defer wg.Done()
		r, err := vm.Boot(ctx, opts.KernelB, opts.Workload, opts.Timeout)
		chB <- vmResult{r, err}
	}()

	wg.Wait()

	resA := <-chA
	resB := <-chB

	if resA.err != nil || resB.err != nil {
		var errs []error
		if resA.err != nil {
			errs = append(errs, fmt.Errorf("kernel A: %w", resA.err))
		}
		if resB.err != nil {
			errs = append(errs, fmt.Errorf("kernel B: %w", resB.err))
		}
		return diff.DiffReport{}, errors.Join(errs...)
	}

	// parse traces
	eventsA, err := trace.Parse(bytes.NewReader(resA.result.TraceData))
	if err != nil {
		return diff.DiffReport{}, fmt.Errorf("parse trace A: %w", err)
	}
	eventsB, err := trace.Parse(bytes.NewReader(resB.result.TraceData))
	if err != nil {
		return diff.DiffReport{}, fmt.Errorf("parse trace B: %w", err)
	}

	if err := checkTraces(eventsA, eventsB); err != nil {
		return diff.DiffReport{}, err
	}

	// parse dmesg
	dmesgA, err := trace.ParseDmesg(bytes.NewReader(resA.result.DmesgData))
	if err != nil {
		return diff.DiffReport{}, fmt.Errorf("parse dmesg A: %w", err)
	}
	dmesgB, err := trace.ParseDmesg(bytes.NewReader(resB.result.DmesgData))
	if err != nil {
		return diff.DiffReport{}, fmt.Errorf("parse dmesg B: %w", err)
	}

	// normalize
	normA := normalize.Normalize(eventsA)
	normB := normalize.Normalize(eventsB)
	normDmesgA := normalize.NormalizeDmesg(dmesgA)
	normDmesgB := normalize.NormalizeDmesg(dmesgB)

	// diff
	report := diff.Compare(normA, normB, normDmesgA, normDmesgB)

	// apply allowlist
	al, err := allowlist.Load(opts.AllowlistPath)
	if err != nil {
		return diff.DiffReport{}, fmt.Errorf("allowlist: %w", err)
	}
	al.Apply(&report)

	// a workload that fails or crashes on one kernel only is a difference, even if its syscalls match
	report.ExitCodeA = resA.result.ExitCode
	report.ExitCodeB = resB.result.ExitCode
	report.SetVerdict()

	return report, nil
}

// checkTraces rejects empty traces: two workloads that never ran would compare as identical.
func checkTraces(a, b []trace.SyscallEvent) error {
	var errs []error
	if len(a) == 0 {
		errs = append(errs, errors.New("kernel A: empty trace, the workload did not run"))
	}
	if len(b) == 0 {
		errs = append(errs, errors.New("kernel B: empty trace, the workload did not run"))
	}
	return errors.Join(errs...)
}
