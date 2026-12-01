// Command aoc26 scaffolds a new day: go run . new DAY
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 2 || args[0] != "new" {
		return fmt.Errorf("usage: go run . new DAY")
	}
	day, err := strconv.Atoi(args[1])
	if err != nil || day < 1 {
		return fmt.Errorf("day must be a positive number")
	}
	directory := fmt.Sprintf("day%02d", day)
	// Mkdir (not MkdirAll) refuses to overwrite an existing day's work.
	if err := os.Mkdir(directory, 0755); err != nil {
		return err
	}
	files := map[string]string{
		"main.go":    fmt.Sprintf(dayTemplate, directory),
		"sample.txt": "",
		"input.txt":  "",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0644); err != nil {
			return err
		}
	}
	fmt.Printf("Created %s. Run it with: go run ./%s -sample\n", directory, directory)
	return nil
}

const dayTemplate = `package main

import "github.com/cheetahbyte/aoc26/harness"

func main() {
	harness.Main(%q, part1, part2)
}

func part1(input string) (any, error) {
	return nil, harness.ErrNotImplemented
}

func part2(input string) (any, error) {
	return nil, harness.ErrNotImplemented
}
`
