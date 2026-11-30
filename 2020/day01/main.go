package main

import (
	"fmt"
	"os"

	"github.com/wkktoria/goaoc/internal/input"
)

const inputPath = "2020/day01/input.txt"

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
	nums := input.Ints(lines)
	seen := make(map[int]bool)

	for i := range len(nums) {
		needed := 2020 - nums[i]

		if seen[needed] {
			return needed * nums[i]
		}

		seen[nums[i]] = true
	}

	return 0
}

func solvePart2(lines []string) int {
	nums := input.Ints(lines)

	for i := range len(nums) {
		seen := make(map[int]bool)

		for j := i + i; j < len(nums); j++ {
			needed := 2020 - nums[i] - nums[j]

			if seen[needed] {
				return nums[i] * needed * nums[j]
			}

			seen[nums[j]] = true
		}
	}

	return 0
}
