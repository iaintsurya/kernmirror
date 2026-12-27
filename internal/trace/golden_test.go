package trace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGoldenTraces(t *testing.T) {
	files, err := filepath.Glob("../../testdata/traces/*.strace")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no golden trace files found in testdata/traces/")
	}

	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			data, err := os.Open(f)
			if err != nil {
				t.Fatal(err)
			}
			defer data.Close()

			events, err := Parse(data)
			if err != nil {
				t.Fatalf("parse failed: %v", err)
			}
			if len(events) == 0 {
				t.Error("parsed zero events from golden trace")
			}
		})
	}
}
