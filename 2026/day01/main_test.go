package main

import "testing"

func TestSolvePart1(t *testing.T) {
	lines := []string{
		"57",
		"57",
		"55",
		"57",
		"76",
		"78",
		"57",
		"45",
		"43",
		"78",
		"43",
		"76",
		"43",
		"78",
		"57",
		"45",
		"57",
		"76",
		"43",
		"43",
		"76",
	}

	got := solvePart1(lines)
	want := 186276

	if got != want {
		t.Errorf("solvePart1() = %v, want %v", got, want)
	}
}

func TestSolvePart2(t *testing.T) {
	lines := []string{
		"57",
		"57",
		"55",
		"57",
		"76",
		"78",
		"57",
		"45",
		"43",
		"78",
		"43",
		"76",
		"43",
		"78",
		"57",
		"45",
		"57",
		"76",
		"43",
		"43",
		"76",
	}

	got := solvePart2(lines)
	want := 193050

	if got != want {
		t.Errorf("solvePart2() = %v, want %v", got, want)
	}
}
