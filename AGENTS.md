# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build and Test Commands

```bash
go build -o licensor    # Build binary
go test ./...           # Run all tests
go test -v ./...        # Run tests with verbose output
go test -run TestName   # Run specific test
go run . list           # Run from source
```

## Architecture

CLI tool that fetches open source license templates from the `github/choosealicense.com` repository.

**Files:**
- `main.go` - CLI entry point with commands: list, search, get, completions
- `github.go` - Fetches license data from GitHub API, parses YAML frontmatter
- `cache.go` - 24-hour cache in `~/.config/licensor/cache.json`

**Data flow:**
1. `getCachedLicenseList()` checks cache validity, fetches from GitHub if stale
2. `getLicenseList()` fetches file list from repo, then concurrently fetches each license
3. `getLicense()` fetches single license file, decodes base64, parses YAML frontmatter + body
4. License type (permissive/copyleft) determined by presence of `same-license` condition

**Key types:**
- `LicenseSummary` - List display (key, name, spdx_id, type)
- `License` - Full license with body, permissions, conditions, limitations
