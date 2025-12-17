// ABOUTME: Tests for license list caching functionality
// ABOUTME: Verifies cache save, load, and expiration behavior

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCacheRoundTrip(t *testing.T) {
	// Use a temp directory for testing
	tmpDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", originalHome)

	licenses := []LicenseSummary{
		{Key: "mit", Name: "MIT License", SpdxID: "MIT"},
		{Key: "apache-2.0", Name: "Apache License 2.0", SpdxID: "Apache-2.0"},
	}

	err := saveCache(licenses)
	if err != nil {
		t.Fatalf("saveCache() error = %v", err)
	}

	// Verify cache file was created
	cacheFile, _ := getCacheFile()
	if _, err := os.Stat(cacheFile); os.IsNotExist(err) {
		t.Error("cache file was not created")
	}

	loaded, err := loadCache()
	if err != nil {
		t.Fatalf("loadCache() error = %v", err)
	}

	if loaded == nil {
		t.Fatal("loadCache() returned nil")
	}

	if len(loaded.Licenses) != len(licenses) {
		t.Errorf("loaded %d licenses, want %d", len(loaded.Licenses), len(licenses))
	}

	if loaded.Licenses[0].Key != "mit" {
		t.Errorf("first license key = %q, want %q", loaded.Licenses[0].Key, "mit")
	}
}

func TestCacheValidity(t *testing.T) {
	// Fresh cache should be valid
	freshCache := &CacheData{
		Licenses:    []LicenseSummary{{Key: "mit"}},
		LastUpdated: time.Now().Format(time.RFC3339),
	}
	if !isCacheValid(freshCache) {
		t.Error("fresh cache should be valid")
	}

	// Old cache should be invalid
	oldCache := &CacheData{
		Licenses:    []LicenseSummary{{Key: "mit"}},
		LastUpdated: time.Now().Add(-25 * time.Hour).Format(time.RFC3339),
	}
	if isCacheValid(oldCache) {
		t.Error("24+ hour old cache should be invalid")
	}

	// Nil cache should be invalid
	if isCacheValid(nil) {
		t.Error("nil cache should be invalid")
	}
}

func TestGetCacheDir(t *testing.T) {
	tmpDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", originalHome)

	cacheDir, err := getCacheDir()
	if err != nil {
		t.Fatalf("getCacheDir() error = %v", err)
	}

	expectedPath := filepath.Join(tmpDir, ".config", "licensor")
	if cacheDir != expectedPath {
		t.Errorf("getCacheDir() = %q, want %q", cacheDir, expectedPath)
	}

	// Directory should exist
	if _, err := os.Stat(cacheDir); os.IsNotExist(err) {
		t.Error("cache directory was not created")
	}
}

func TestLoadCacheNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", originalHome)

	cache, err := loadCache()
	if err != nil {
		t.Fatalf("loadCache() on nonexistent cache should not error, got: %v", err)
	}
	if cache != nil {
		t.Error("loadCache() on nonexistent cache should return nil")
	}
}
