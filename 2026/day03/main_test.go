package main

import "testing"

func TestSolvePart1(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		want  int
	}{
		{
			name: "1 square no. 1",
			lines: []string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#",
			},
			want: 1,
		},
		{
			name: "1 square no. 2",
			lines: []string{
				".#..#",
				".....",
				".....",
				".#..#",
				".....",
			},
			want: 1,
		},
		{
			name: "1 square no. 3",
			lines: []string{
				".....",
				".....",
				".##..",
				".##..",
				".....",
			},
			want: 1,
		},
		{
			name: "1 square no. 4",
			lines: []string{
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#",
			},
			want: 1,
		},
		{
			name: "2 squares no. 1",
			lines: []string{
				"#..#",
				".##.",
				".##.",
				"#..#",
			},
			want: 2,
		},
		{
			name: "2 squares no. 2",
			lines: []string{
				"#...#",
				".....",
				"..#.#",
				".....",
				"#.#.#",
			},
			want: 2,
		},
		{
			name: "2 squares no. 3",
			lines: []string{
				"#...#..",
				".......",
				"..#...#",
				".......",
				"#...#..",
				".......",
				"..#...#",
			},
			want: 2,
		},
		{
			name: "2 squares no. 4",
			lines: []string{
				".##..",
				".##.#",
				".....",
				"#.##.",
				"..##.",
			},
			want: 2,
		},
		{
			name: "5 squares",
			lines: []string{
				"#.#.#",
				".....",
				"#.#.#",
				".....",
				"#.#.#",
			},
			want: 5,
		},
		{
			name: "30 squares",
			lines: []string{
				"#####",
				"#####",
				"#####",
				"#####",
				"#####",
			},
			want: 30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := solvePart1(tt.lines)
			if got != tt.want {
				t.Errorf("solvePart1() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSolvePart2(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		want  int
	}{
		{
			name: "1 square no. 1",
			lines: []string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#",
			},
			want: 1,
		},
		{
			name: "1 square no. 2",
			lines: []string{
				".#...",
				"....#",
				".....",
				"#....",
				"...#.",
			},
			want: 1,
		},
		{
			name: "1 square no. 3",
			lines: []string{
				"..#..",
				".....",
				"#...#",
				".....",
				"..#..",
			},
			want: 1,
		},
		{
			name: "1 square no. 4",
			lines: []string{
				"....#..",
				".......",
				"#......",
				".......",
				"......#",
				".......",
				"..#....",
			},
			want: 1,
		},
		{
			name: "6 squares no. 1",
			lines: []string{
				"#..#..#",
				".......",
				".......",
				"#..#..#",
				".......",
				".......",
				"#..#..#",
			},
			want: 6,
		},
		{
			name: "6 squares no. 2",
			lines: []string{
				"..#....",
				"....#..",
				".#....#",
				"...#...",
				"#....#.",
				"..#....",
				"....#..",
			},
			want: 6,
		},
		{
			name: "5 squares",
			lines: []string{
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#",
			},
			want: 5,
		},
		{
			name: "196 squares",
			lines: []string{
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
			},
			want: 196,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := solvePart2(tt.lines)
			if got != tt.want {
				t.Errorf("solvePart2() = %v, want %v", got, tt.want)
			}
		})
	}
}
