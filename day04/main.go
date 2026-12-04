package main

import (
	"strings"

	"github.com/cheetahbyte/aoc26/harness"
)

func main() {
	harness.Main("day04", part1, part2)
}

func isValid(barcode string, k int) bool {
	m := make(map[int]byte)

	if k <= 0 {
		return false
	}

	for i := range len(barcode) {
		char := barcode[i]
		if char == '?' {
			continue
		}

		idx := i % k

		if existing, ok := m[idx]; ok && existing != char {
			return false
		}

		m[idx] = char
	}

	return true
}

func part1(input string) (any, error) {
	lines := strings.Split(input, "\n")
	count := 0
	for _, line := range lines {
		for k := 1; k <= len(line); k++ {
			if isValid(line, k) {
				count += k
				break
			}
		}
	}
	return count, nil
}

func part2(input string) (any, error) {
	line := strings.Join(strings.Split(input, "\n"), "")
	count := 0

	for k := 1; k <= len(line); k++ {
		if isValid(line, k) {
			count += k
			break
		}
	}

	return count, nil
}
