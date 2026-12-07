package main

import (
	"strings"
	"testing"
)

func TestInitRefusesToOverwrite(t *testing.T) {
	dir := t.TempDir()
	if err := cmdInit([]string{"--dir", dir, "--org", "Test", "--country", "AE"}); err != nil {
		t.Fatalf("first init: %v", err)
	}

	err := cmdInit([]string{"--dir", dir, "--org", "Test", "--country", "AE"})
	if err == nil || !strings.Contains(err.Error(), "already initialized") {
		t.Fatalf("second init: %v", err)
	}
}
