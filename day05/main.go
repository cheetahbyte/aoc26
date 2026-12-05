package main

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/cheetahbyte/aoc26/harness"
)

func main() {
	harness.Main("day05", part1, part2)
}
func press(value int, butt string) int {
	if butt == "[oct]" {
		oct := strconv.FormatInt(int64(value), 8)
		value, _ = strconv.Atoi(oct)
		return value
	}

	if butt == "[bksp]" {
		return value / 10
	}

	re := regexp.MustCompile(`\[(?P<op>[*/])?(?P<value1>\d+)(?:->(?P<value2>\d+))?\]`)

	matches := re.FindStringSubmatch(butt)
	if matches == nil {
		return value
	}

	op := matches[re.SubexpIndex("op")]
	value1 := matches[re.SubexpIndex("value1")]
	value2 := matches[re.SubexpIndex("value2")]

	// Case [<op><value>]
	if op != "" {
		val, _ := strconv.Atoi(value1)
		if op == "*" {
			value *= val
		} else {
			value /= val
		}
		return value
	}

	// Case [<value>-><value>]
	if value2 != "" {
		s := strconv.Itoa(value)
		s = strings.ReplaceAll(s, value1, value2)
		value, _ = strconv.Atoi(s)
		return value
	}

	// Case [<value>]
	s := strconv.Itoa(value) + value1
	value, _ = strconv.Atoi(s)
	return value
}

func part1(input string) (any, error) {
	buttons := strings.Fields(input)

	seen := map[int]bool{0: true}
	current := map[int]bool{0: true}

	for range 3 {
		next := make(map[int]bool)

		for value := range current {
			for _, butt := range buttons {
				result := press(value, butt)
				next[result] = true
				seen[result] = true
			}
		}

		current = next
	}

	sum := 0
	for value := range seen {
		sum += value
	}

	return sum, nil
}

func part2(input string) (any, error) {
	buttons := strings.Fields(input)

	seen := map[int]bool{0: true}
	current := map[int]bool{0: true}

	for len(current) > 0 {
		next := make(map[int]bool)

		for value := range current {
			for _, butt := range buttons {
				result := press(value, butt)

				if result > 9999 || seen[result] {
					continue
				}

				next[result] = true
				seen[result] = true
			}
		}

		current = next
	}

	sum := 0
	for value := range seen {
		sum += value
	}

	return sum, nil
}
