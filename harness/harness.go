// Package harness runs Advent of Code solutions with shared input and timing.
package harness

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ErrNotImplemented marks a part you haven't solved yet.
var ErrNotImplemented = errors.New("not implemented")

// Solver receives the input with CRLF converted to LF and one final newline
// removed. The returned answer is printed with %v.
type Solver func(input string) (any, error)

// Main runs a day's solutions. Run it from the repository root; directory
// holds input.txt and sample.txt.
func Main(directory string, part1, part2 Solver) {
	part := flag.Int("part", 0, "run only part 1 or 2")
	sample := flag.Bool("sample", false, "use sample.txt instead of input.txt")
	flag.Parse()
	if *part < 0 || *part > 2 {
		fail(errors.New("-part must be 1 or 2"))
	}

	name := "input.txt"
	if *sample {
		name = "sample.txt"
	}
	data, err := os.ReadFile(filepath.Join(directory, name))
	if err != nil {
		fail(err)
	}
	input := strings.TrimSuffix(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")

	for i, solve := range []Solver{part1, part2} {
		if *part != 0 && *part != i+1 {
			continue
		}
		start := time.Now()
		answer, err := solve(input)
		elapsed := time.Since(start)
		switch {
		case errors.Is(err, ErrNotImplemented):
			fmt.Printf("Part %d: not implemented\n", i+1)
		case err != nil:
			fail(fmt.Errorf("part %d: %w", i+1, err))
		default:
			fmt.Printf("Part %d: %v (%s)\n", i+1, answer, elapsed)
		}
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
