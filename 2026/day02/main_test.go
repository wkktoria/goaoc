package main

import "testing"

func TestSolvePart1(t *testing.T) {
	tests := []struct {
		content string
		want    int
	}{
		{
			content: "obbvb",
			want:    16,
		},
		{
			content: "roygbv",
			want:    11,
		},
		{
			content: "vbgyor",
			want:    30,
		},
		{
			content: "vvvvvv",
			want:    35,
		},
	}

	for _, tt := range tests {
		t.Run(tt.content, func(t *testing.T) {
			got := solvePart1([]string{tt.content})
			if got != tt.want {
				t.Errorf("solvePart1() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSolvePart2(t *testing.T) {
	tests := []struct {
		content string
		want    int
	}{
		{
			content: "rybryb",
			want:    32,
		},
		{
			content: "vrvbvg",
			want:    33,
		},
		{
			content: "groovyyoyo",
			want:    55,
		},
		{
			content: "roygbvroygbvroygbv",
			want:    103,
		},
	}

	for _, tt := range tests {
		t.Run(tt.content, func(t *testing.T) {
			got := solvePart2([]string{tt.content})
			if got != tt.want {
				t.Errorf("solvePart2() = %v, want %v", got, tt.want)
			}
		})
	}
}
