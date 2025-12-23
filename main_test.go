// ABOUTME: Unit tests for CLI command functionality
// ABOUTME: Tests helper functions without external dependencies

package main

import (
	"os"
	"testing"
)

func TestHasFzf(t *testing.T) {
	result := hasFzf()
	t.Logf("fzf available: %v", result)
}

func TestHasGhCli(t *testing.T) {
	result := hasGhCli()
	t.Logf("gh CLI available: %v", result)
}

func TestFileExists(t *testing.T) {
	tempFile := t.TempDir() + "/test.txt"

	if fileExists(tempFile) {
		t.Error("Non-existent file should not exist")
	}

	err := os.WriteFile(tempFile, []byte("test"), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	if !fileExists(tempFile) {
		t.Error("Existing file should exist")
	}
}

func TestPrintUsage(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("printUsage() panicked: %v", r)
		}
	}()

	printUsage()
}
