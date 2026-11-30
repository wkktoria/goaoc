package input

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func Lines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		lines = append(lines, strings.TrimSuffix(scanner.Text(), "\r"))
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}

func Ints(lines []string) []int {
	var nums []int

	for _, line := range lines {
		num, err := strconv.Atoi(line)
		if err != nil {
			continue
		}
		nums = append(nums, num)
	}

	return nums
}
