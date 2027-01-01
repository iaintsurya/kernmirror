package allowlist

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/iaintsurya/kernmirror/internal/diff"
	"gopkg.in/yaml.v3"
)

type Rule struct {
	Syscall string `yaml:"syscall"`
	Field   string `yaml:"field"`  // "return" or "errno"; empty ignores any difference
	Action  string `yaml:"action"` // "ignore"
}

type Allowlist struct {
	Rules []Rule `yaml:"rules"`
}

func Load(path string) (*Allowlist, error) {
	if path == "" {
		return &Allowlist{}, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// a misspelled key must be an error: a rule that lost its syscall or field would hide every difference
	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)
	var al Allowlist
	if err := dec.Decode(&al); err != nil && err != io.EOF {
		return nil, err
	}
	for i, r := range al.Rules {
		if err := r.check(); err != nil {
			return nil, fmt.Errorf("rule %d: %w", i+1, err)
		}
	}
	return &al, nil
}

func (r Rule) check() error {
	if r.Syscall == "" {
		return fmt.Errorf("syscall is required")
	}
	if r.Field != "" && r.Field != "return" && r.Field != "errno" {
		return fmt.Errorf("unknown field %q, want return or errno", r.Field)
	}
	if r.Action != "ignore" {
		return fmt.Errorf("unknown action %q, want ignore", r.Action)
	}
	return nil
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
	report.SetVerdict()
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
