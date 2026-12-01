package input

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLines(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{
			name:    "multiple lines",
			content: "first\nsecond\nthird\n",
			want:    []string{"first", "second", "third"},
		},
		{
			name:    "empty file",
			content: "",
			want:    nil,
		},
		{
			name:    "empty lines",
			content: "first\n\nthird\n",
			want:    []string{"first", "", "third"},
		},
		{
			name:    "no trailing newline",
			content: "first\nsecond",
			want:    []string{"first", "second"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "input.txt")

			if err := os.WriteFile(path, []byte(tt.content), 0644); err != nil {
				t.Fatal(err)
			}

			got, err := Lines(path)
			if err != nil {
				t.Fatalf("Lines() error = %v", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Lines() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLinesFileNotFound(t *testing.T) {
	_, err := Lines(filepath.Join(t.TempDir(), "missing.txt"))
	if err == nil {
		t.Fatal("Lines() expected an error for a missing file")
	}
}

func TestInts(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		want  []int
	}{
		{
			name:  "positive numbers",
			lines: []string{"1", "2", "3"},
			want:  []int{1, 2, 3},
		},
		{
			name:  "negative numbers",
			lines: []string{"-1", "-2", "-3"},
			want:  []int{-1, -2, -3},
		},
		{
			name:  "zero",
			lines: []string{"0", "0"},
			want:  []int{0, 0},
		},
		{
			name:  "mixed valid and invalid values",
			lines: []string{"10", "abc", "-5", "", "20"},
			want:  []int{10, -5, 20},
		},
		{
			name:  "empty input",
			lines: []string{},
			want:  nil,
		},
		{
			name:  "all invalid values",
			lines: []string{"abc", "", "hello"},
			want:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Ints(tt.lines)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Ints() = %v, want %v", got, tt.want)
			}
		})
	}
}
