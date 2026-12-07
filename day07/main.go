package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/cheetahbyte/aoc26/harness"
)

func main() {
	harness.Main("day07", part1, part2)
}

type Point struct {
	x int
	y int
}

type Instruction struct {
	self        string
	concerns    []string
	coordinates Point
	kind        string
}

func parsePoint(s string) Point {
	x, y, _ := strings.Cut(s, ",")
	px, _ := strconv.Atoi(x)
	py, _ := strconv.Atoi(y)
	return Point{x: px, y: py}
}

func parse(input string) []Instruction {
	var instructions []Instruction

	for line := range strings.SplitSeq(input, "\n") {
		s := strings.Fields(line)
		if len(s) == 0 {
			continue
		}

		instr := Instruction{
			self:     s[0],
			concerns: []string{s[0]},
		}

		switch s[2] {
		case "between":
			instr.kind = "between"
			instr.concerns = append(instr.concerns, s[3], s[5])
		case "at":
			instr.kind = "at"
			instr.coordinates = parsePoint(s[3])
		default:
			instr.kind = "from"
			instr.coordinates = parsePoint(s[2])
			instr.concerns = append(instr.concerns, s[4])
		}

		instructions = append(instructions, instr)
	}

	return instructions
}

func resolve(input string, target string) (any, error) {
	instructions := parse(input)
	ids := make(map[string]int)

	id := func(name string) int {
		if i, ok := ids[name]; ok {
			return i
		}
		i := len(ids)
		ids[name] = i
		return i
	}

	for _, instr := range instructions {
		id(instr.self)
		for _, name := range instr.concerns {
			id(name)
		}
	}

	targetIdx, ok := ids[target]
	if !ok {
		return nil, fmt.Errorf("unknown point: %s", target)
	}

	n := len(ids)

	// Sparse equations with two right-hand sides: x and y.
	type Equation struct {
		coeff map[int]float64
		x, y  float64
	}

	pivots := make(map[int]Equation)
	const eps = 1e-9

	for _, instr := range instructions {
		row := Equation{
			coeff: make(map[int]float64),
		}

		a := id(instr.self)

		switch instr.kind {
		case "at":
			row.coeff[a] = 1
			row.x = float64(instr.coordinates.x)
			row.y = float64(instr.coordinates.y)

		case "from":
			row.coeff[a] += 1
			row.coeff[id(instr.concerns[1])] -= 1
			row.x = float64(instr.coordinates.x)
			row.y = float64(instr.coordinates.y)

		case "between":
			row.coeff[a] += 2
			row.coeff[id(instr.concerns[1])] -= 1
			row.coeff[id(instr.concerns[2])] -= 1
		}

		// Gaussian elimination.
		for {
			pivot := n

			for i, v := range row.coeff {
				if math.Abs(v) > eps && i < pivot {
					pivot = i
				}
			}

			if pivot == n {
				if math.Abs(row.x) > eps || math.Abs(row.y) > eps {
					return nil, fmt.Errorf("inconsistent equations")
				}
				break
			}

			factor := row.coeff[pivot]

			if existing, ok := pivots[pivot]; ok {
				for i, v := range existing.coeff {
					row.coeff[i] -= factor * v
					if math.Abs(row.coeff[i]) < eps {
						delete(row.coeff, i)
					}
				}

				row.x -= factor * existing.x
				row.y -= factor * existing.y
			} else {
				for i := range row.coeff {
					row.coeff[i] /= factor
				}

				row.x /= factor
				row.y /= factor
				pivots[pivot] = row
				break
			}
		}
	}

	// Reduce the target variable using the solved equations.
	coeff := map[int]float64{targetIdx: 1}
	var x, y float64

	for i := 0; i < n; i++ {
		factor := coeff[i]

		if math.Abs(factor) < eps {
			continue
		}

		row, ok := pivots[i]
		if !ok {
			return nil, fmt.Errorf("underdetermined point: %s", target)
		}

		x += factor * row.x
		y += factor * row.y

		for j, v := range row.coeff {
			coeff[j] -= factor * v
		}
	}

	return fmt.Sprintf("%d,%d",
		int(math.Round(x)),
		int(math.Round(y)),
	), nil
}

func part1(input string) (any, error) {
	return resolve(input, "SHOVEL")
}

func part2(input string) (any, error) {
	return resolve(input, "X")
}
