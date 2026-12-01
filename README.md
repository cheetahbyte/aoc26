# Advent of Code Go harness

A dependency-free harness for Advent of Code. Requires Go 1.22 or later.
Run commands from the repository root.

## Start a day

Day 1 is scaffolded. For another day, run:

```sh
go run . new 2
```

This creates `day02/main.go`, `sample.txt`, and `input.txt`.
Existing day directories are never overwritten.

1. Paste your puzzle input into `day02/input.txt`.
2. Paste the puzzle's example into `day02/sample.txt`.
3. Implement `part1` and `part2` in `day02/main.go`.

Each part has this signature:

```go
func part1(input string) (any, error)
```

Return the answer directly, for example `return total, nil`.
Unfinished parts return `harness.ErrNotImplemented`; the other part still runs.
Other errors stop the run with a nonzero exit status.

The harness converts CRLF to LF and removes one final newline.

## Run a solution

```sh
go run ./day01            # both parts, input.txt
go run ./day01 -sample    # both parts, sample.txt
go run ./day01 -part 2    # only part 2
```

Each answer is printed with its execution time, excluding compilation and input loading.

## Keep inputs private

`day*/input.txt` is ignored by Git. The harness doesn't download puzzles or submit answers.
