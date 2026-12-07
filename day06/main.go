package main

import (
	"fmt"
	"strings"

	"github.com/cheetahbyte/aoc26/harness"
)

func main() {
	harness.Main("day06", part1, part2)
}

func part1(input string) (any, error) {
	instructions := strings.Split(input, "\n")
	connections := map[string][]string{}
	// build connections
	for _, instr := range instructions {
		splitInstruction := strings.Split(instr, "-")
		connectedLight := splitInstruction[0]
		connectedTo := strings.Split(splitInstruction[1], ",")
		connections[connectedLight] = append(connections[connectedLight], connectedTo...)
		for _, light := range connectedTo {
			connections[light] = append(connections[light], connectedLight)
		}
	}
	//
	queue := []string{}
	visited := map[string]bool{}

	for k, v := range connections {
		if len(v) < 4 {
			queue = append(queue, k)
			visited[k] = true
		}
	}

	var center string

	for i := 0; i < len(queue); i++ {
		center = queue[i]

		for _, neighbor := range connections[center] {
			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}

	return center, nil
}

func part2(input string) (any, error) {
	instructions := strings.Split(strings.TrimSpace(input), "\n")
	connections := map[string][]string{}

	// Build connections
	for _, instr := range instructions {
		splitInstruction := strings.Split(instr, "-")
		connectedLight := splitInstruction[0]
		connectedTo := strings.Split(splitInstruction[1], ",")

		connections[connectedLight] = append(
			connections[connectedLight], connectedTo...,
		)

		for _, light := range connectedTo {
			connections[light] = append(
				connections[light], connectedLight,
			)
		}
	}

	// Find corners
	var corners []string

	for k, v := range connections {
		if len(v) == 2 {
			corners = append(corners, k)
		}
	}

	if len(corners) != 4 {
		return nil, fmt.Errorf("expected 4 corners, got %d", len(corners))
	}

	// Find two adjacent corners
	a := bfs(connections, corners[0])
	bKey := corners[1]

	for _, k := range corners[1:] {
		if a[k] < a[bKey] {
			bKey = k
		}
	}

	b := bfs(connections, bKey)
	side := a[bKey]

	// Calculate relative coordinates
	coords := func(k string) (int, int) {
		x := (a[k] - b[k] + side) / 2
		y := a[k] - x
		return x, y
	}

	// Try all eight possible orientations
	for _, swap := range []bool{false, true} {
		for _, sx := range []int{-1, 1} {
			for _, sy := range []int{-1, 1} {
				transform := func(k string) (int, int) {
					x, y := coords(k)

					if swap {
						x, y = y, x
					}

					return x * sx, y * sy
				}

				// Align light 1
				x1, y1 := transform("1")
				dx, dy := 47-x1, 30-y1

				// Verify lights 2 and 3
				x2, y2 := transform("2")
				x3, y3 := transform("3")

				if x2+dx == 29 && y2+dy == 59 &&
					x3+dx == 56 && y3+dy == 35 {
					x, y := transform("2026")

					return fmt.Sprintf("%d,%d", x+dx, y+dy), nil
				}
			}
		}
	}

	return nil, fmt.Errorf("no valid orientation")
}

func bfs(connections map[string][]string, start string) map[string]int {
	queue := []string{start}
	distances := map[string]int{start: 0}

	for i := 0; i < len(queue); i++ {
		current := queue[i]

		for _, neighbor := range connections[current] {
			if _, visited := distances[neighbor]; !visited {
				distances[neighbor] = distances[current] + 1
				queue = append(queue, neighbor)
			}
		}
	}

	return distances
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
