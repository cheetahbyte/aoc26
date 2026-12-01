package main

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/cheetahbyte/aoc26/harness"
)

func main() {
	harness.Main("day01", part1, part2)
}

func part1(input string) (any, error) {
	split := strings.Split(input, "\n")
	counts := make(map[int]int)
	for _, number := range split {
		val, _ := strconv.Atoi(number)
		counts[val] += 1
	}
	keys := slices.Collect(maps.Keys(counts))

	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(counts[b], counts[a])
	})

	top3 := keys[:min(3, len(keys))]

	sum := 1

	for _, v := range top3 {
		sum *= v
	}

	return sum, nil
}

func part2(input string) (any, error) {
	split := strings.Split(input, "\n")
	counts := make(map[int]int)
	for _, number := range split {
		val, _ := strconv.Atoi(number)
		counts[val] += 1
	}
	keys := slices.Collect(maps.Keys(counts))

	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(counts[a], counts[b])
	})

	top3 := keys[:min(3, len(keys))]

	sum := 1

	for _, v := range top3 {
		sum *= v
	}

	return sum, nil
}
