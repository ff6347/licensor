// ABOUTME: CLI tool for fetching open source license templates
// ABOUTME: Supports list, search (fzf), get commands with caching

package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	command := os.Args[1]

	switch command {
	case "--help", "-h", "help":
		printUsage()
	case "list":
		handleList()
	case "search":
		handleSearch()
	case "get":
		if len(os.Args) < 3 {
			fmt.Println("Error: license key required")
			fmt.Println("Usage: licensor get <license>")
			os.Exit(1)
		}
		license := os.Args[2]
		handleGet(license)
	case "completions":
		handleCompletions()
	default:
		fmt.Printf("Error: unknown command '%s'\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("licensor - A minimal CLI for fetching open source license templates")
	fmt.Println("")
	fmt.Println("Usage:")
	fmt.Println("  licensor list              List all available licenses")
	fmt.Println("  licensor search            Interactive fuzzy search (requires fzf)")
	fmt.Println("  licensor get <license>     Fetch specific license")
	fmt.Println("  licensor completions       Generate fish shell completions")
	fmt.Println("")
	fmt.Println("Examples:")
	fmt.Println("  licensor list")
	fmt.Println("  licensor search")
	fmt.Println("  licensor get mit")
	fmt.Println("  licensor get apache-2.0 > LICENSE")
}

func handleList() {
	licenses, err := getCachedLicenseList()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// Sort by key for consistent output
	sort.Slice(licenses, func(i, j int) bool {
		return licenses[i].Key < licenses[j].Key
	})

	// Calculate column widths
	keyWidth, nameWidth := 0, 0
	for _, lic := range licenses {
		if len(lic.Key) > keyWidth {
			keyWidth = len(lic.Key)
		}
		if len(lic.Name) > nameWidth {
			nameWidth = len(lic.Name)
		}
	}

	for _, lic := range licenses {
		fmt.Printf("%-*s  %-*s  %s\n", keyWidth, lic.Key, nameWidth, lic.Name, lic.Type)
	}
}

func handleSearch() {
	if !hasFzf() {
		fmt.Println("Error: fzf not found. Please install fzf for interactive search.")
		fmt.Println("Visit: https://github.com/junegunn/fzf#installation")
		os.Exit(1)
	}

	licenses, err := getCachedLicenseList()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// Sort by key for consistent display
	sort.Slice(licenses, func(i, j int) bool {
		return licenses[i].Key < licenses[j].Key
	})

	// Calculate column widths
	keyWidth, nameWidth := 0, 0
	for _, lic := range licenses {
		if len(lic.Key) > keyWidth {
			keyWidth = len(lic.Key)
		}
		if len(lic.Name) > nameWidth {
			nameWidth = len(lic.Name)
		}
	}

	// Format for fzf display
	var items []string
	keyMap := make(map[string]string)
	for _, lic := range licenses {
		display := fmt.Sprintf("%-*s  %-*s  %s", keyWidth, lic.Key, nameWidth, lic.Name, lic.Type)
		items = append(items, display)
		keyMap[display] = lic.Key
	}

	selected, err := runFzf(items)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if selected == "" {
		os.Exit(0)
	}

	key := keyMap[selected]
	handleGetInteractive(key)
}

func handleGet(key string) {
	license, err := getLicense(key)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Print(license.Body)
}

func handleGetInteractive(key string) {
	if fileExists("LICENSE") {
		action := promptForAction()
		switch action {
		case "cancel":
			fmt.Println("Cancelled.")
			os.Exit(0)
		case "overwrite":
			writeLicense(key, false)
		case "append":
			writeLicense(key, true)
		}
	} else {
		writeLicense(key, false)
	}
}

func getCachedLicenseList() ([]LicenseSummary, error) {
	cache, err := loadCache()
	if err == nil && isCacheValid(cache) {
		return cache.Licenses, nil
	}

	licenses, err := getLicenseList()
	if err != nil {
		if cache != nil {
			return cache.Licenses, nil
		}
		return nil, err
	}

	saveCache(licenses)
	return licenses, nil
}

func hasFzf() bool {
	_, err := exec.LookPath("fzf")
	return err == nil
}

func runFzf(items []string) (string, error) {
	cmd := exec.Command("fzf", "--height", "40%", "--reverse", "--border")

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return "", err
	}

	go func() {
		defer stdin.Close()
		for _, item := range items {
			fmt.Fprintln(stdin, item)
		}
	}()

	output, err := cmd.Output()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			if exitError.ExitCode() == 130 {
				return "", nil
			}
		}
		return "", err
	}

	return strings.TrimSpace(string(output)), nil
}

func fileExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil
}

func promptForAction() string {
	fmt.Println("LICENSE already exists. What would you like to do?")
	fmt.Println("  [o] Overwrite")
	fmt.Println("  [a] Append")
	fmt.Println("  [c] Cancel")
	fmt.Print("Choice (o/a/c): ")

	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return "cancel"
	}

	choice := strings.ToLower(strings.TrimSpace(scanner.Text()))
	switch choice {
	case "o", "overwrite":
		return "overwrite"
	case "a", "append":
		return "append"
	case "c", "cancel", "":
		return "cancel"
	default:
		fmt.Printf("Invalid choice '%s'. Cancelled.\n", choice)
		return "cancel"
	}
}

func writeLicense(key string, append bool) {
	license, err := getLicense(key)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	var file *os.File
	if append {
		file, err = os.OpenFile("LICENSE", os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Printf("Error opening LICENSE: %v\n", err)
			os.Exit(1)
		}
		fmt.Fprintf(file, "\n---\n\n%s\n", license.Body)
	} else {
		file, err = os.Create("LICENSE")
		if err != nil {
			fmt.Printf("Error creating LICENSE: %v\n", err)
			os.Exit(1)
		}
		fmt.Fprintf(file, "%s\n", license.Body)
	}

	file.Close()

	action := "Created"
	if append {
		action = "Appended to"
	}
	fmt.Printf("%s LICENSE with %s license\n", action, license.Name)
}

func handleCompletions() {
	generateFishCompletions()
}

func generateFishCompletions() {
	fmt.Print(`# Fish completions for licensor
# Install: licensor completions > ~/.config/fish/completions/licensor.fish

# Complete subcommands
complete -c licensor -f -n "__fish_use_subcommand" -a "list" -d "List all available licenses"
complete -c licensor -f -n "__fish_use_subcommand" -a "search" -d "Interactive fuzzy search (requires fzf)"
complete -c licensor -f -n "__fish_use_subcommand" -a "get" -d "Fetch specific license"
complete -c licensor -f -n "__fish_use_subcommand" -a "completions" -d "Generate fish shell completions"
complete -c licensor -f -n "__fish_use_subcommand" -a "help" -d "Show help information"

# Complete help flags
complete -c licensor -f -s h -l help -d "Show help information"

# Complete license keys for 'get' command
complete -c licensor -f -n "__fish_seen_subcommand_from get" -a "(licensor list 2>/dev/null | cut -f1)"
`)
}
