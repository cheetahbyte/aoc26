package main

import (
	"strings"

	"github.com/cheetahbyte/aoc26/harness"
)

func main() {
	harness.Main("day03", part1, part2)
}

type Point struct {
	x int
	y int
}

func part1(input string) (any, error) {
	grid := [][]bool{}
	for _, line := range strings.Split(strings.TrimSpace(input), "\n") {
		row := make([]bool, len(line))
		for x := 0; x < len(line); x++ {
			row[x] = line[x] == '#'
		}
		grid = append(grid, row)
	}

	points := []Point{}

	for r, _ := range grid {
		for c, _ := range grid[r] {
			if grid[r][c] {
				points = append(points, Point{x: r, y: c})
			}
		}
	}

	count := 0

	for _, point := range points {
		maxD := min(
			len(grid)-1-point.x,
			len(grid[0])-1-point.y,
		)
		for d := 1; d <= maxD; d++ {
			r, c := point.x, point.y

			topRight := grid[r][c+d]
			bottomLeft := grid[r+d][c]
			bottomRight := grid[r+d][c+d]
			if topRight && bottomLeft && bottomRight {
				count++
			}
		}
	}
	return count, nil
}

func inBounds(grid [][]bool, p Point) bool {
	return p.x >= 0 && p.x < len(grid) &&
		p.y >= 0 && p.y < len(grid[p.x])
}

func part2(input string) (any, error) {
	grid := [][]bool{}
	for _, line := range strings.Split(strings.TrimSpace(input), "\n") {
		row := make([]bool, len(line))
		for x := 0; x < len(line); x++ {
			row[x] = line[x] == '#'
		}
		grid = append(grid, row)
	}

	points := []Point{}

	for r, _ := range grid {
		for c, _ := range grid[r] {
			if grid[r][c] {
				points = append(points, Point{x: r, y: c})
			}
		}
	}

	count := 0

	for i, a := range points {
		for _, b := range points[i+1:] {
			dx := b.x - a.x
			dy := b.y - a.y
			for _, sign := range []int{1, -1} {
				rx := -dy * sign
				ry := dx * sign

				c := Point{x: b.x + rx, y: b.y + ry}
				d := Point{x: a.x + rx, y: a.y + ry}
				if !inBounds(grid, c) || !inBounds(grid, d) {
					continue
				}
				if grid[c.x][c.y] && grid[d.x][d.y] {
					count++
				}
			}
		}
	}
	// because every square is counted four times (each side)
	return count / 4, nil
}
