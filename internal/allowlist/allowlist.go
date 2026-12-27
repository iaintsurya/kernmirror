package allowlist

import (
	"fmt"
	"os"
	"strings"

	"github.com/iaintsurya/kernmirror/internal/diff"
	"gopkg.in/yaml.v3"
)

type Rule struct {
	Syscall string `yaml:"syscall"`
	Field   string `yaml:"field"`  // "return", "errno", "args"
	Action  string `yaml:"action"` // "ignore"
}

type Allowlist struct {
	Rules []Rule `yaml:"rules"`
}

func Load(path string) (*Allowlist, error) {
	if path == "" {
		return &Allowlist{}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var al Allowlist
	if err := yaml.Unmarshal(data, &al); err != nil {
		return nil, err
	}
	return &al, nil
}

func (al *Allowlist) Apply(report *diff.DiffReport) {
	if len(al.Rules) == 0 {
		return
	}

	var kept []diff.SyscallDiff
	for _, d := range report.SyscallDiffs {
		if al.matches(d) {
			report.NoiseFiltered++
		} else {
			kept = append(kept, d)
		}
	}
	report.SyscallDiffs = kept
	if kept == nil {
		report.SyscallDiffs = []diff.SyscallDiff{}
	}
	if len(report.SyscallDiffs) == 0 && len(report.DmesgDiffs) == 0 {
		report.Verdict = "identical"
		report.Summary = ""
	} else {
		highCount := 0
		for _, d := range report.SyscallDiffs {
			if d.Severity == diff.SeverityHigh {
				highCount++
			}
		}
		report.Summary = fmt.Sprintf("%d behavioral, %d structural, %d noise filtered, %d dmesg",
			highCount, len(report.SyscallDiffs)-highCount, report.NoiseFiltered, len(report.DmesgDiffs))
	}
}

func (al *Allowlist) matches(d diff.SyscallDiff) bool {
	for _, r := range al.Rules {
		if r.Action != "ignore" {
			continue
		}
		if r.Syscall != "" && !strings.EqualFold(r.Syscall, d.Syscall) {
			continue
		}
		if r.Field != "" {
			switch r.Field {
			case "return":
				if d.ReturnA == d.ReturnB {
					continue
				}
			case "errno":
				if d.ErrnoA == d.ErrnoB {
					continue
				}
			}
		}
		return true
	}
	return false
}
