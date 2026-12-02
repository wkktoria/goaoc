package main

import (
	"fmt"
	"os"
	"slices"

	"github.com/wkktoria/goaoc/internal/input"
)

const inputPath = "2026/day02/input.txt"

func main() {
	lines, err := input.Lines(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read input: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Part 1:", solvePart1(lines))
	fmt.Println("Part 2:", solvePart2(lines))
}

func solvePart1(lines []string) int {
	order := "roygbv"

	total := 0
	prev := 0
	for _, c := range lines[0] {
		current := slices.Index([]rune(order), c)
		if current > prev {
			total += current - prev
		} else {
			total += (6 + current) - prev
		}
		prev = current
	}

	return total
}

func solvePart2(lines []string) int {
	order := "roygbv"

	count := make(map[rune]int)
	for _, c := range lines[0] {
		count[c]++
	}

	pos := make(map[rune]int)
	for i, c := range order {
		pos[c] = i
	}

	current := 'r'
	total := 0
	for n := len(lines[0]); n > 0; n-- {
		best := rune(0)
		bestDist := -1

		for _, c := range order {
			if count[c] == 0 {
				continue
			}

			dist := (pos[c] - pos[current] + 6) % 6
			if dist == 0 {
				dist = 6
			}

			if dist > bestDist {
				bestDist = dist
				best = c
			}
		}

		total += bestDist
		count[best]--
		current = best
	}

	return total
}
