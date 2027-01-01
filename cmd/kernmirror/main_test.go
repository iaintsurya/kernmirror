package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckKVM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kvm")
	if _, err := checkKVM(path); err == nil {
		t.Error("a missing device passed")
	}

	// usable by this user but closed to everyone else, like /dev/kvm with mode 0660
	if err := os.WriteFile(path, nil, 0o660); err != nil {
		t.Fatal(err)
	}
	if _, err := checkKVM(path); err != nil {
		t.Errorf("an accessible device failed: %v", err)
	}

	if os.Getuid() == 0 {
		t.Skip("root can open any file")
	}
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := checkKVM(path); err == nil {
		t.Error("an inaccessible device passed")
	}
}
