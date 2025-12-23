// ABOUTME: Unit tests for license fetching logic
// ABOUTME: Tests metadata and parsing without hitting external APIs

package main

import (
	"testing"
)

func TestCCLicenseMetadata(t *testing.T) {
	expectedLicenses := []struct {
		key    string
		name   string
		spdxID string
		ltype  string
	}{
		{"cc-by-nd-4.0", "Creative Commons Attribution No Derivatives 4.0 International", "CC-BY-ND-4.0", "restrictive"},
		{"cc-by-nc-4.0", "Creative Commons Attribution Non Commercial 4.0 International", "CC-BY-NC-4.0", "non-commercial"},
		{"cc-by-nc-sa-4.0", "Creative Commons Attribution Non Commercial Share Alike 4.0 International", "CC-BY-NC-SA-4.0", "non-commercial"},
		{"cc-by-nc-nd-4.0", "Creative Commons Attribution Non Commercial No Derivatives 4.0 International", "CC-BY-NC-ND-4.0", "non-commercial"},
	}

	for _, exp := range expectedLicenses {
		meta, ok := ccLicenseMetadata[exp.key]
		if !ok {
			t.Errorf("ccLicenseMetadata missing key %q", exp.key)
			continue
		}
		if meta.Name != exp.name {
			t.Errorf("ccLicenseMetadata[%q].Name = %q, want %q", exp.key, meta.Name, exp.name)
		}
		if meta.SpdxID != exp.spdxID {
			t.Errorf("ccLicenseMetadata[%q].SpdxID = %q, want %q", exp.key, meta.SpdxID, exp.spdxID)
		}
		if meta.Type != exp.ltype {
			t.Errorf("ccLicenseMetadata[%q].Type = %q, want %q", exp.key, meta.Type, exp.ltype)
		}
	}
}

func TestGetCCLicenseNotFound(t *testing.T) {
	_, err := getCCLicense("cc-invalid-license")
	if err == nil {
		t.Error("getCCLicense(invalid) should return error")
	}
}

func TestDetermineLicenseType(t *testing.T) {
	tests := []struct {
		conditions []string
		want       string
	}{
		{[]string{"include-copyright"}, "permissive"},
		{[]string{"include-copyright", "same-license"}, "copyleft"},
		{[]string{"same-license--file"}, "copyleft"},
		{[]string{"same-license--library"}, "copyleft"},
		{[]string{}, "permissive"},
	}

	for _, tt := range tests {
		got := determineLicenseType(tt.conditions)
		if got != tt.want {
			t.Errorf("determineLicenseType(%v) = %q, want %q", tt.conditions, got, tt.want)
		}
	}
}

func TestParseLicenseFile(t *testing.T) {
	content := `---
title: MIT License
spdx-id: MIT
description: A short permissive license.
permissions:
  - commercial-use
  - modifications
conditions:
  - include-copyright
limitations:
  - liability
---

MIT License

Copyright (c) [year] [fullname]

Permission is hereby granted...`

	fm, body, err := parseLicenseFile(content)
	if err != nil {
		t.Fatalf("parseLicenseFile() error = %v", err)
	}

	if fm.Title != "MIT License" {
		t.Errorf("Title = %q, want %q", fm.Title, "MIT License")
	}

	if fm.SpdxID != "MIT" {
		t.Errorf("SpdxID = %q, want %q", fm.SpdxID, "MIT")
	}

	if len(fm.Permissions) != 2 {
		t.Errorf("Permissions count = %d, want 2", len(fm.Permissions))
	}

	if len(fm.Conditions) != 1 {
		t.Errorf("Conditions count = %d, want 1", len(fm.Conditions))
	}

	if len(fm.Limitations) != 1 {
		t.Errorf("Limitations count = %d, want 1", len(fm.Limitations))
	}

	if body == "" {
		t.Error("body should not be empty")
	}

	if body[:11] != "MIT License" {
		t.Errorf("body should start with 'MIT License', got %q", body[:11])
	}
}

func TestParseLicenseFileMissingFrontmatter(t *testing.T) {
	content := `No frontmatter here`

	_, _, err := parseLicenseFile(content)
	if err == nil {
		t.Error("parseLicenseFile() should error on missing frontmatter")
	}
}

func TestParseLicenseFileUnclosedFrontmatter(t *testing.T) {
	content := `---
title: Test
No closing marker`

	_, _, err := parseLicenseFile(content)
	if err == nil {
		t.Error("parseLicenseFile() should error on unclosed frontmatter")
	}
}
