// ABOUTME: Fetches license data from github/choosealicense.com repo
// ABOUTME: Parses YAML frontmatter for metadata (permissions, conditions, type)

package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strings"

	"gopkg.in/yaml.v3"
)

type LicenseSummary struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	SpdxID string `json:"spdx_id"`
	Type   string `json:"type"` // "permissive" or "copyleft"
}

type License struct {
	Key          string   `json:"key"`
	Name         string   `json:"name"`
	SpdxID       string   `json:"spdx_id"`
	Body         string   `json:"body"`
	Description  string   `json:"description"`
	Permissions  []string `json:"permissions"`
	Conditions   []string `json:"conditions"`
	Limitations  []string `json:"limitations"`
	Type         string   `json:"type"` // "permissive" or "copyleft"
}

type licenseFrontmatter struct {
	Title       string   `yaml:"title"`
	SpdxID      string   `yaml:"spdx-id"`
	Description string   `yaml:"description"`
	Permissions []string `yaml:"permissions"`
	Conditions  []string `yaml:"conditions"`
	Limitations []string `yaml:"limitations"`
	Hidden      bool     `yaml:"hidden"`
}

type repoContent struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

func hasGhCli() bool {
	_, err := exec.LookPath("gh")
	return err == nil
}

func executeGhCommand(endpoint string) ([]byte, error) {
	cmd := exec.Command("gh", "api", endpoint, "-H", "X-GitHub-Api-Version: 2022-11-28")
	return cmd.Output()
}

func makeHttpRequest(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("not found")
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

func fetchFromGitHub(endpoint string) ([]byte, error) {
	if hasGhCli() {
		data, err := executeGhCommand(endpoint)
		if err == nil {
			return data, nil
		}
	}

	url := "https://api.github.com" + endpoint
	return makeHttpRequest(url)
}

func parseLicenseFile(content string) (*licenseFrontmatter, string, error) {
	// License files have YAML frontmatter between --- markers
	if !strings.HasPrefix(content, "---\n") {
		return nil, "", fmt.Errorf("missing YAML frontmatter")
	}

	// Find the closing ---
	rest := content[4:] // skip opening ---\n
	endIdx := strings.Index(rest, "\n---")
	if endIdx == -1 {
		return nil, "", fmt.Errorf("unclosed YAML frontmatter")
	}

	yamlContent := rest[:endIdx]
	body := strings.TrimSpace(rest[endIdx+4:]) // skip \n---

	var fm licenseFrontmatter
	err := yaml.Unmarshal([]byte(yamlContent), &fm)
	if err != nil {
		return nil, "", fmt.Errorf("failed to parse YAML: %w", err)
	}

	return &fm, body, nil
}

func determineLicenseType(conditions []string) string {
	for _, cond := range conditions {
		if cond == "same-license" || cond == "same-license--file" || cond == "same-license--library" {
			return "copyleft"
		}
	}
	return "permissive"
}

func getLicenseList() ([]LicenseSummary, error) {
	data, err := fetchFromGitHub("/repos/github/choosealicense.com/contents/_licenses")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch license list: %w", err)
	}

	var files []repoContent
	err = json.Unmarshal(data, &files)
	if err != nil {
		return nil, fmt.Errorf("failed to parse license list: %w", err)
	}

	// Collect keys to fetch
	var keys []string
	for _, file := range files {
		if !strings.HasSuffix(file.Name, ".txt") {
			continue
		}
		keys = append(keys, strings.TrimSuffix(file.Name, ".txt"))
	}

	// Fetch licenses concurrently
	type result struct {
		license *License
		err     error
	}
	results := make(chan result, len(keys))

	for _, key := range keys {
		go func(k string) {
			lic, err := getLicense(k)
			results <- result{license: lic, err: err}
		}(key)
	}

	var licenses []LicenseSummary
	for range keys {
		r := <-results
		if r.err != nil || r.license == nil {
			continue
		}
		licenses = append(licenses, LicenseSummary{
			Key:    r.license.Key,
			Name:   r.license.Name,
			SpdxID: r.license.SpdxID,
			Type:   r.license.Type,
		})
	}

	// Add CC licenses not in choosealicense.com
	for key, meta := range ccLicenseMetadata {
		licenses = append(licenses, LicenseSummary{
			Key:    key,
			Name:   meta.Name,
			SpdxID: meta.SpdxID,
			Type:   meta.Type,
		})
	}

	return licenses, nil
}

func getLicense(key string) (*License, error) {
	// Route CC licenses not in choosealicense.com to CC fetcher
	if _, ok := ccLicenseMetadata[key]; ok {
		return getCCLicense(key)
	}

	endpoint := fmt.Sprintf("/repos/github/choosealicense.com/contents/_licenses/%s.txt", key)
	data, err := fetchFromGitHub(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch license '%s': %w", key, err)
	}

	var content repoContent
	err = json.Unmarshal(data, &content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse response for '%s': %w", key, err)
	}

	// Decode base64 content
	decoded, err := base64.StdEncoding.DecodeString(content.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to decode content for '%s': %w", key, err)
	}

	fm, body, err := parseLicenseFile(string(decoded))
	if err != nil {
		return nil, fmt.Errorf("failed to parse license '%s': %w", key, err)
	}

	// Skip hidden licenses
	if fm.Hidden {
		return nil, fmt.Errorf("license '%s' is hidden", key)
	}

	licenseType := determineLicenseType(fm.Conditions)

	return &License{
		Key:         key,
		Name:        fm.Title,
		SpdxID:      fm.SpdxID,
		Body:        body,
		Description: fm.Description,
		Permissions: fm.Permissions,
		Conditions:  fm.Conditions,
		Limitations: fm.Limitations,
		Type:        licenseType,
	}, nil
}
