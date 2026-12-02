package main

import (
	"strings"

	"github.com/cheetahbyte/aoc26/harness"
)

const (
	colors       = "roygbv"
	sortedColors = "rvbgyo"
)

func At(target string, slice []string) int {
	index := -1
	for i, val := range slice {
		if val == target {
			index = i
			break
		}
	}
	return index
}

func main() {
	harness.Main("day02", part1, part2)
}

func distance(program, colors string) int {
	currentPosition := 0
	dst := 0

	for i := 0; i < len(program); i++ {
		instructionAt := strings.IndexByte(colors, program[i])

		steps := (instructionAt - currentPosition + len(colors)) % len(colors)
		if steps == 0 {
			steps = len(colors)
		}

		dst += steps
		currentPosition = instructionAt
	}

	return dst
}

func part1(input string) (any, error) {

	d := distance(input, colors)

	return d, nil
}

func sort(input []string) map[string]int {
	// rybryb -> rrbbyy
	var buckets = make(map[string]int)
	for _, val := range input {
		buckets[val] += 1
	}

	return buckets
}

func part2(input string) (any, error) {
	var sorted strings.Builder

	for _, color := range sortedColors {
		c := string(color)
		sorted.WriteString(strings.Repeat(c, strings.Count(input, c)))
	}

	return distance(sorted.String(), colors), nil
}
