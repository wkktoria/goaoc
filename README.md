# goaoc

My solutions for [Advent of Code](https://adventofcode.com), written in Go 🐹.

## Requirements

- [Go](https://go.dev/dl) 1.22+

## Usage

### Run a solution

```bash
go run ./<year>/day<day>
```

Example:

```bash
go run ./2020/day01
```


### Run tests

Run tests for a specific day:

```bash
go test ./<year>/day<day>
```

Example:

```bash
go test ./2020/day01
```

Run tests for all years and days:

```bash
go test ./...
```

### Generate a new day

Create the directory and starter files (`main.go`, `main_test.go`, and `input.txt`) for a given year and day:

```bash
chmod +x scripts/new-day.sh
./scripts/new-day.sh <year> <day>
```

Example:

```bash
./scripts/new-day.sh 2026 1
```

This creates:

```text
2026/
    day01/
        input.txt
        main_test.go
        main.go
```

### Download input

Download the Advent of Code input for an existing day:

```bash
chmod +x scripts/fetch-input.sh
./scripts/fetch-input.sh <year> <day> <session>
```

Example:

```bash
./scripts/fetch-input.sh 2026 1 abc123...
```

This downloads the input to:

```text
2026/
    day01/
        input.txt
```

The session token is your session cookie from [Advent of Code](https://adventofcode.com).

## Project structure

```text
./
    2020/ # Solutions for Advent of Code 2020
        day01/ # Day 1 solution, tests, and input
        day02/ # Day 2 solution, tests, and input
    internal/ # Shared internal packages
        input/ # Helpers for reading and parsing input files
    scripts/ # Development helper scripts
    go.mod # Go module definition and dependencies
    README.md # Project documentation
```
