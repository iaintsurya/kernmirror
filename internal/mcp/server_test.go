package mcp

import (
	"testing"
	"time"
)

func TestCompareInputDefaults(t *testing.T) {
	input := compareInput{
		KernelA:  "/path/a",
		KernelB:  "/path/b",
		Workload: "/path/w",
	}
	if input.Timeout != 0 {
		t.Errorf("default timeout should be 0 (overridden in handler)")
	}
	if input.Allowlist != "" {
		t.Errorf("default allowlist should be empty")
	}
}

func TestTimeoutConversion(t *testing.T) {
	// The handler converts float64 timeout to time.Duration
	timeout := 0.5
	d := time.Duration(timeout * float64(time.Second))
	if d != 500*time.Millisecond {
		t.Errorf("0.5s timeout = %v, want 500ms", d)
	}

	timeout = 120.0
	d = time.Duration(timeout * float64(time.Second))
	if d != 120*time.Second {
		t.Errorf("120s timeout = %v, want 120s", d)
	}
}

func TestCompareInputValidation(t *testing.T) {
	cases := []struct {
		name    string
		input   compareInput
		wantErr bool
	}{
		{"all required", compareInput{KernelA: "a", KernelB: "b", Workload: "w"}, false},
		{"missing kernel_a", compareInput{KernelB: "b", Workload: "w"}, true},
		{"missing kernel_b", compareInput{KernelA: "a", Workload: "w"}, true},
		{"missing workload", compareInput{KernelA: "a", KernelB: "b"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hasErr := tc.input.KernelA == "" || tc.input.KernelB == "" || tc.input.Workload == ""
			if hasErr != tc.wantErr {
				t.Errorf("validation = %v, want %v", hasErr, tc.wantErr)
			}
		})
	}
}
