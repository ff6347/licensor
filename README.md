# licensor

A minimal CLI for fetching open source license templates. Uses [choosealicense.com](https://choosealicense.com/) and [creativecommons.org](https://creativecommons.org/) as data sources, providing 50+ licenses including Creative Commons variants.

License types: permissive, copyleft, non-commercial, restrictive.

## Prerequisites

- [Go](https://go.dev/) 1.21+ (for installation)
- [gh](https://cli.github.com/) (optional, for authenticated GitHub API requests)
- [fzf](https://github.com/junegunn/fzf) (optional, for `licensor search`)

## Installation

### Homebrew

```bash
brew install ff6347/tap/licensor
```

### Go

```bash
go install github.com/ff6347/licensor@latest
```

### Build from source

```bash
git clone https://github.com/ff6347/licensor.git
cd licensor
go build -o licensor
```

## Usage

```bash
licensor list              # List all licenses with type
licensor search            # Interactive fuzzy search (requires fzf)
licensor get mit           # Output license text to stdout
licensor get apache-2.0 > LICENSE
licensor get cc-by-nc-sa-4.0 > LICENSE  # Creative Commons
```

## Development

```bash
go test ./...              # Run tests
go run . list              # Run from source
```

## License

CC-BY-4.0
