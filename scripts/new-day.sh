#!/usr/bin/env bash

set -euo pipefail

if [[ $# -ne 2 ]]; then
    echo "Usage: $0 <year> <day>"
    exit 1
fi

year="$1"
day="$2"

if ! [[ "$year" =~ ^[0-9]{4}$ ]] || ! [[ "$day" =~ ^[0-9]{1,2}$ ]]; then
    echo "Invalid year or day"
    exit 1
fi

day_num=$((10#$day))

if (( day_num < 1 || day_num > 25 )); then
    echo "Day must be between 1 and 25"
    exit 1
fi

printf -v day "%02d" "$day_num"

dir="${year}/day${day}"

mkdir -p "$dir"

if [[ -e "$dir/main.go" || -e "$dir/main_test.go" ]]; then
    echo "Files already exist in $dir"
    exit 1
fi

cat > "$dir/main.go" <<EOF
package main

import (
    "fmt"
    "os"

    "github.com/wkktoria/goaoc/internal/input"
)

const inputPath = "${dir}/input.txt"

func main() {
    lines, err := input.Lines(inputPath)
    if err != nil {
        fmt.Fprintf(os.Stderr, "read input: %v\\n", err)
        os.Exit(1)
    }

    fmt.Println("Part 1:", solvePart1(lines))
    fmt.Println("Part 2:", solvePart2(lines))
}

func solvePart1(lines []string) int {
    return 0
}

func solvePart2(lines []string) int {
    return 0
}
EOF

cat > "$dir/main_test.go" <<'EOF'
package main

import "testing"

func TestSolvePart1(t *testing.T) {
	lines := []string{}

	got := solvePart1(lines)
	want := 0 // TODO: Add expected result

	if got != want {
		t.Errorf("solvePart1() = %v, want %v", got, want)
	}
}

func TestSolvePart2(t *testing.T) {
	lines := []string{}

	got := solvePart2(lines)
	want := 0 // TODO: Add expected result

	if got != want {
		t.Errorf("solvePart2() = %v, want %v", got, want)
	}
}
EOF

touch "$dir/input.txt"

echo "Created $dir"