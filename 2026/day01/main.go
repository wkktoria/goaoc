package main

import (
	"fmt"
	"os"
	"sort"

	"github.com/wkktoria/goaoc/internal/input"
)

const inputPath = "2026/day01/input.txt"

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
	pairs := pairsFromMap(countMap(nums))
	pairs.sortPairs(true)
	return pairs.top3Product()
}

func solvePart2(lines []string) int {
	nums := input.Ints(lines)
	pairs := pairsFromMap(countMap(nums))
	pairs.sortPairs(false)
	return pairs.top3Product()
}

func countMap(nums []int) map[int]int {
	m := make(map[int]int)

	for _, num := range nums {
		m[num]++
	}

	return m
}

func pairsFromMap(m map[int]int) pairs {
	pairs := make([]pair, 0, len(m))

	for num, count := range m {
		pairs = append(pairs, pair{num, count})
	}

	return pairs
}

func (p pairs) sortPairs(reverse bool) {
	sort.Slice(p, func(i, j int) bool {
		if reverse {
			return p[i].count > p[j].count
		}
		return p[i].count < p[j].count
	})
}

func (p pairs) top3Product() int {
	return p[0].num * p[1].num * p[2].num
}

type pair struct {
	num   int
	count int
}

type pairs []pair
