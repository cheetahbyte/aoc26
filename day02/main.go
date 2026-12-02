package main

import (
	"strings"

	"github.com/cheetahbyte/aoc26/harness"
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

func absInt(x int) int {
	return absDiffInt(x, 0)
}

func absDiffInt(x, y int) int {
	if x < y {
		return y - x
	}
	return x - y
}

func main() {
	harness.Main("day02", part1, part2)
	// red (r), orange (o), yellow (y), green (g), blue (b), and violet (v).
}

func distance(program, colors []string) int {
	currentPosition := 0
	dst := 0
	for _, instruction := range program {
		instructionAt := At(instruction, colors)
		steps := (instructionAt - currentPosition + 6) % 6
		if steps == 0 {
			steps = 6
		}

		dst += steps
		currentPosition = instructionAt
	}
	return dst
}

func part1(input string) (any, error) {
	splitted := strings.Split(input, "")
	colors := []string{"r", "o", "y", "g", "b", "v"}

	d := distance(splitted, colors)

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
	splitted := strings.Split(input, "")
	colors := []string{"r", "o", "y", "g", "b", "v"}
	sortedColors := []string{"r", "v", "b", "g", "y", "o"}

	buckets := sort(splitted)

	sorted := make([]string, 0, len(splitted))

	for _, color := range sortedColors {
		sorted = append(sorted, strings.Split(strings.Repeat(color, buckets[color]), "")...)
	}

	d := distance(sorted, colors)

	return d, nil
}
