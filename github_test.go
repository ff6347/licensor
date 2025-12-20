// ABOUTME: Tests for license fetching from choosealicense.com
// ABOUTME: Verifies license list, metadata, and individual license fetching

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

	// Should have many more licenses than GitHub API (47 vs 13)
	if len(licenses) < 40 {
		t.Errorf("getLicenseList() returned %d licenses, want at least 40", len(licenses))
	}

	// Check that MIT license exists with metadata
	var mit *LicenseSummary
	for i := range licenses {
		if licenses[i].Key == "mit" {
			mit = &licenses[i]
			break
		}
	}
	if mit == nil {
		t.Fatal("getLicenseList() did not include MIT license")
	}

	if mit.Name != "MIT License" {
		t.Errorf("MIT license name = %q, want %q", mit.Name, "MIT License")
	}

	if mit.SpdxID != "MIT" {
		t.Errorf("MIT license SpdxID = %q, want %q", mit.SpdxID, "MIT")
	}

	// MIT should be permissive (no same-license condition)
	if mit.Type != "permissive" {
		t.Errorf("MIT license type = %q, want %q", mit.Type, "permissive")
	}
}

func TestGetLicenseListIncludesCC(t *testing.T) {
	licenses, err := getLicenseList()
	if err != nil {
		t.Fatalf("getLicenseList() error = %v", err)
	}

	// CC licenses from choosealicense.com
	ccLicenses := []string{"cc-by-4.0", "cc-by-sa-4.0", "cc0-1.0"}
	for _, ccKey := range ccLicenses {
		found := false
		for _, lic := range licenses {
			if lic.Key == ccKey {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("getLicenseList() missing Creative Commons license: %s", ccKey)
		}
	}
}

func TestGetLicenseListIncludesAdditionalCC(t *testing.T) {
	licenses, err := getLicenseList()
	if err != nil {
		t.Fatalf("getLicenseList() error = %v", err)
	}

	// CC licenses fetched from creativecommons.org
	additionalCC := []struct {
		key   string
		ltype string
	}{
		{"cc-by-nd-4.0", "restrictive"},
		{"cc-by-nc-4.0", "non-commercial"},
		{"cc-by-nc-sa-4.0", "non-commercial"},
		{"cc-by-nc-nd-4.0", "non-commercial"},
	}

	for _, cc := range additionalCC {
		var found *LicenseSummary
		for i := range licenses {
			if licenses[i].Key == cc.key {
				found = &licenses[i]
				break
			}
		}
		if found == nil {
			t.Errorf("getLicenseList() missing CC license: %s", cc.key)
			continue
		}
		if found.Type != cc.ltype {
			t.Errorf("getLicenseList() %s type = %q, want %q", cc.key, found.Type, cc.ltype)
		}
	}
}

func TestGetLicenseListIncludesISC(t *testing.T) {
	licenses, err := getLicenseList()
	if err != nil {
		t.Fatalf("getLicenseList() error = %v", err)
	}

	found := false
	for _, lic := range licenses {
		if lic.Key == "isc" {
			found = true
			break
		}
	}
	if !found {
		t.Error("getLicenseList() missing ISC license")
	}
}

func TestGetLicenseListCopyleft(t *testing.T) {
	licenses, err := getLicenseList()
	if err != nil {
		t.Fatalf("getLicenseList() error = %v", err)
	}

	// GPL-3.0 should be copyleft
	var gpl *LicenseSummary
	for i := range licenses {
		if licenses[i].Key == "gpl-3.0" {
			gpl = &licenses[i]
			break
		}
	}
	if gpl == nil {
		t.Fatal("getLicenseList() did not include GPL-3.0 license")
	}

	if gpl.Type != "copyleft" {
		t.Errorf("GPL-3.0 license type = %q, want %q", gpl.Type, "copyleft")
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

	// Check metadata
	if len(license.Permissions) == 0 {
		t.Error("license.Permissions should not be empty")
	}

	if len(license.Conditions) == 0 {
		t.Error("license.Conditions should not be empty")
	}

	if license.Type != "permissive" {
		t.Errorf("license.Type = %q, want %q", license.Type, "permissive")
	}
}

func TestGetLicenseNotFound(t *testing.T) {
	_, err := getLicense("nonexistent-license-xyz")
	if err == nil {
		t.Error("getLicense(nonexistent) should return error")
	}
}

func TestGetLicenseCC(t *testing.T) {
	// Test that getLicense routes CC license keys correctly
	license, err := getLicense("cc-by-nc-sa-4.0")
	if err != nil {
		t.Fatalf("getLicense(cc-by-nc-sa-4.0) error = %v", err)
	}

	if license.Key != "cc-by-nc-sa-4.0" {
		t.Errorf("license.Key = %q, want %q", license.Key, "cc-by-nc-sa-4.0")
	}

	if license.Type != "non-commercial" {
		t.Errorf("license.Type = %q, want %q", license.Type, "non-commercial")
	}

	if !strings.Contains(license.Body, "NonCommercial") {
		t.Error("license.Body should contain 'NonCommercial'")
	}
}

func TestGetCCLicense(t *testing.T) {
	license, err := getCCLicense("cc-by-nc-sa-4.0")
	if err != nil {
		t.Fatalf("getCCLicense(cc-by-nc-sa-4.0) error = %v", err)
	}

	if license.Key != "cc-by-nc-sa-4.0" {
		t.Errorf("license.Key = %q, want %q", license.Key, "cc-by-nc-sa-4.0")
	}

	if license.Name != "Creative Commons Attribution Non Commercial Share Alike 4.0 International" {
		t.Errorf("license.Name = %q, want correct CC name", license.Name)
	}

	if license.SpdxID != "CC-BY-NC-SA-4.0" {
		t.Errorf("license.SpdxID = %q, want %q", license.SpdxID, "CC-BY-NC-SA-4.0")
	}

	if license.Type != "non-commercial" {
		t.Errorf("license.Type = %q, want %q", license.Type, "non-commercial")
	}

	if !strings.Contains(license.Body, "NonCommercial") {
		t.Error("license.Body should contain 'NonCommercial'")
	}

	if !strings.Contains(license.Body, "Creative Commons") {
		t.Error("license.Body should contain 'Creative Commons'")
	}
}

func TestGetCCLicenseNotFound(t *testing.T) {
	_, err := getCCLicense("cc-invalid-license")
	if err == nil {
		t.Error("getCCLicense(invalid) should return error")
	}
}

func TestCCLicenseMetadata(t *testing.T) {
	// Test that CC license metadata is defined correctly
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
