package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/wkktoria/goaoc/internal/input"
)

const inputPath = "2026/day03/input.txt"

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
	height := len(lines)
	width := len(lines[0])
	m := parseGrid(lines, width, height)

	squares := 0
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if m[y*width+x] == 0 {
				continue
			}

			maxT := min(height-y, width-x)
			for t := 1; t < maxT; t++ {
				if m[y*width+x+t] == 1 &&
					m[(y+t)*width+x] == 1 &&
					m[(y+t)*width+x+t] == 1 {
					squares++
				}
			}
		}
	}

	return squares
}

func solvePart2(lines []string) int {
	height := len(lines)
	width := len(lines[0])
	m := parseGrid(lines, width, height)

	squares := 0
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			maxT := min(height-y, width-x)
			for t := 1; t < maxT; t++ {
				for r := 0; r < t; r++ {
					if m[y*width+x+r] == 1 &&
						m[(y+r)*width+x+t] == 1 &&
						m[(y+t-r)*width+x] == 1 &&
						m[(y+t)*width+x+t-r] == 1 {
						squares++
					}
				}
			}
		}
	}

	return squares
}

func parseGrid(lines []string, width, height int) []byte {
	m := make([]byte, width*height)
	for y := 0; y < height; y++ {
		line := strings.Split(lines[y], "")
		for x := 0; x < width; x++ {
			if line[x] == "#" {
				m[y*width+x] = 1
			}
		}
	}
	return m
}
