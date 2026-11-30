package main

import "testing"

func TestSolvePart1(t *testing.T) {
	lines := []string{
		"1721",
		"979",
		"366",
		"299",
		"675",
		"1456",
	}

	got := solvePart1(lines)
	want := 514579

	if got != want {
		t.Errorf("solvePart1() = %v, want %v", got, want)
	}
}

func TestSolvePart2(t *testing.T) {
	lines := []string{
		"1721",
		"979",
		"366",
		"299",
		"675",
		"1456",
	}

	got := solvePart2(lines)
	want := 241861950

	if got != want {
		t.Errorf("solvePart1() = %v, want %v", got, want)
	}
}
