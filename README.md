# licensor

A minimal CLI for fetching open source license templates. Uses [choosealicense.com](https://choosealicense.com/) as its data source, providing 47 licenses with metadata about permissions, conditions, and whether they're permissive or copyleft.

## Installation

```bash
go install github.com/ff6347/licensor@latest
```

Or build from source:

```bash
git clone https://github.com/ff6347/licensor.git
cd licensor
go build -o licensor
```

## Usage

```bash
licensor list              # List all licenses with type (permissive/copyleft)
licensor search            # Interactive fuzzy search (requires fzf)
licensor get mit           # Output license text to stdout
licensor get apache-2.0 > LICENSE
```

## Development

```bash
go test ./...              # Run tests
go run . list              # Run from source
```

## License

CC-BY-4.0
