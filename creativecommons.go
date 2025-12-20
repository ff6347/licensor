// ABOUTME: Fetches Creative Commons licenses from creativecommons.org
// ABOUTME: Provides metadata and plaintext license bodies for CC licenses not in choosealicense.com

package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

// ccLicenseMeta holds metadata for a Creative Commons license
type ccLicenseMeta struct {
	Name   string
	SpdxID string
	Type   string
}

// ccLicenseMetadata contains the CC 4.0 licenses not available in choosealicense.com
var ccLicenseMetadata = map[string]ccLicenseMeta{
	"cc-by-nd-4.0": {
		Name:   "Creative Commons Attribution No Derivatives 4.0 International",
		SpdxID: "CC-BY-ND-4.0",
		Type:   "restrictive",
	},
	"cc-by-nc-4.0": {
		Name:   "Creative Commons Attribution Non Commercial 4.0 International",
		SpdxID: "CC-BY-NC-4.0",
		Type:   "non-commercial",
	},
	"cc-by-nc-sa-4.0": {
		Name:   "Creative Commons Attribution Non Commercial Share Alike 4.0 International",
		SpdxID: "CC-BY-NC-SA-4.0",
		Type:   "non-commercial",
	},
	"cc-by-nc-nd-4.0": {
		Name:   "Creative Commons Attribution Non Commercial No Derivatives 4.0 International",
		SpdxID: "CC-BY-NC-ND-4.0",
		Type:   "non-commercial",
	},
}

// getCCLicense fetches a Creative Commons license from creativecommons.org
func getCCLicense(key string) (*License, error) {
	meta, ok := ccLicenseMetadata[key]
	if !ok {
		return nil, fmt.Errorf("unknown CC license: %s", key)
	}

	// Convert key to URL path: cc-by-nc-sa-4.0 -> by-nc-sa
	urlPath := strings.TrimPrefix(key, "cc-")
	urlPath = strings.TrimSuffix(urlPath, "-4.0")

	url := fmt.Sprintf("https://creativecommons.org/licenses/%s/4.0/legalcode.txt", urlPath)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch CC license: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("CC license fetch returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read CC license body: %w", err)
	}

	return &License{
		Key:    key,
		Name:   meta.Name,
		SpdxID: meta.SpdxID,
		Body:   strings.TrimSpace(string(body)),
		Type:   meta.Type,
	}, nil
}
