// ABOUTME: Tests for GitHub license API interactions
// ABOUTME: Verifies license list and individual license fetching

package main

import (
	"strings"
	"testing"
)

func TestGetLicenseList(t *testing.T) {
	licenses, err := getLicenseList()
	if err != nil {
		t.Fatalf("getLicenseList() error = %v", err)
	}

	if len(licenses) == 0 {
		t.Error("getLicenseList() returned empty list")
	}

	// Check that MIT license exists (it's a common one)
	found := false
	for _, lic := range licenses {
		if lic.Key == "mit" {
			found = true
			if lic.Name != "MIT License" {
				t.Errorf("MIT license name = %q, want %q", lic.Name, "MIT License")
			}
			break
		}
	}
	if !found {
		t.Error("getLicenseList() did not include MIT license")
	}
}

func TestGetLicense(t *testing.T) {
	license, err := getLicense("mit")
	if err != nil {
		t.Fatalf("getLicense(mit) error = %v", err)
	}

	if license.Key != "mit" {
		t.Errorf("license.Key = %q, want %q", license.Key, "mit")
	}

	if license.Name != "MIT License" {
		t.Errorf("license.Name = %q, want %q", license.Name, "MIT License")
	}

	if !strings.Contains(license.Body, "MIT License") {
		t.Error("license.Body does not contain 'MIT License'")
	}

	if !strings.Contains(license.Body, "Permission is hereby granted") {
		t.Error("license.Body does not contain expected MIT text")
	}
}

func TestGetLicenseNotFound(t *testing.T) {
	_, err := getLicense("nonexistent-license-xyz")
	if err == nil {
		t.Error("getLicense(nonexistent) should return error")
	}
}
