package main

import (
	"math"
	"strconv"
	"strings"

	"github.com/cheetahbyte/aoc26/harness"
)

func charAt(seed string, pos int) byte {
	size := len(seed)

	for pos >= size {
		p := pos - size

		n := int((math.Sqrt(8*float64(p)+1)-1)/2) + 1

		previousLength := size + n*(n-1)/2
		offset := pos - previousLength

		pos = 2*n - 2 - offset
	}

	return seed[pos]
}

func main() {
	harness.Main("day08", part1, part2)
}

func part1(input string) (any, error) {
	lines := strings.Split(input, "\n")
	seed := strings.TrimSpace(strings.Split(lines[0], ":")[1])
	start, _ := strconv.Atoi(strings.TrimSpace(strings.Split(lines[1], ":")[1]))
	length, _ := strconv.Atoi(strings.TrimSpace(strings.Split(lines[2], ":")[1]))

	var str strings.Builder

	for i := range length {
		str.WriteByte(charAt(seed, start-1+i))
	}

	return str.String(), nil
}

func part2(input string) (any, error) {
	lines := strings.Split(input, "\n")
	seed := strings.TrimSpace(strings.Split(lines[0], ":")[1])
	start, _ := strconv.Atoi(strings.TrimSpace(strings.Split(lines[1], ":")[1]))
	length, _ := strconv.Atoi(strings.TrimSpace(strings.Split(lines[2], ":")[1]))

	newStart := start + 100000000000000
	var str strings.Builder

	for i := range length {
		str.WriteByte(charAt(seed, newStart-1+i))
	}

	return str.String(), nil
}
