// ABOUTME: GitHub license API interactions
// ABOUTME: Fetches license list and individual license content from GitHub

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os/exec"
)

type LicenseSummary struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	SpdxID string `json:"spdx_id"`
}

type License struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	SpdxID      string `json:"spdx_id"`
	Body        string `json:"body"`
	Description string `json:"description"`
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

func getLicenseList() ([]LicenseSummary, error) {
	data, err := fetchFromGitHub("/licenses")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch licenses: %w", err)
	}

	var licenses []LicenseSummary
	err = json.Unmarshal(data, &licenses)
	if err != nil {
		return nil, fmt.Errorf("failed to parse licenses: %w", err)
	}

	return licenses, nil
}

func getLicense(key string) (*License, error) {
	endpoint := fmt.Sprintf("/licenses/%s", key)
	data, err := fetchFromGitHub(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch license '%s': %w", key, err)
	}

	var license License
	err = json.Unmarshal(data, &license)
	if err != nil {
		return nil, fmt.Errorf("failed to parse license '%s': %w", key, err)
	}

	return &license, nil
}
