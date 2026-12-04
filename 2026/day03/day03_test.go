package day03

import (
	"fmt"
	"testing"
)

func TestCountSquares(t *testing.T) {
	tests := []struct {
		input []string
		want  int
	}{
		{
			input: []string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#",
			},
			want: 1,
		},
		{
			input: []string{
				".#..#",
				".....",
				".....",
				".#..#",
				".....",
			},
			want: 1,
		},
		{
			input: []string{
				".....",
				".....",
				".##..",
				".##..",
				".....",
			},
			want: 1,
		},
		{
			input: []string{
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#",
			},
			want: 1,
		},
		{
			input: []string{
				"#..#",
				".##.",
				".##.",
				"#..#",
			},
			want: 2,
		},
		{
			input: []string{
				"#...#",
				".....",
				"..#.#",
				".....",
				"#.#.#",
			},
			want: 2,
		},
		{
			input: []string{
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
			input: []string{
				".##..",
				".##.#",
				".....",
				"#.##.",
				"..##.",
			},
			want: 2,
		},
		{
			input: []string{
				"#.#.#",
				".....",
				"#.#.#",
				".....",
				"#.#.#",
			},
			want: 5,
		},
		{
			input: []string{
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
		title := fmt.Sprintf("%dx%d: %d squares",
			len(tt.input[0]),
			len(tt.input),
			tt.want)
		t.Run(title, func(t *testing.T) {
			forest := NewForest(tt.input)
			if got := CountSquares(forest); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCountRotatedSquares(t *testing.T) {
	tests := []struct {
		input []string
		want  int
	}{
		{
			input: []string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#",
			},
			want: 1,
		},
		{
			input: []string{
				".#...",
				"....#",
				".....",
				"#....",
				"...#.",
			},
			want: 1,
		},
		{
			input: []string{
				"..#..",
				".....",
				"#...#",
				".....",
				"..#..",
			},
			want: 1,
		},
		{
			input: []string{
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
			input: []string{
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#",
			},
			want: 5,
		},
		{
			input: []string{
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
			input: []string{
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
			input: []string{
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
		name := fmt.Sprintf("%dx%d: %d squares",
			len(tt.input[0]),
			len(tt.input),
			tt.want)
		t.Run(name, func(t *testing.T) {
			forest := NewForest(tt.input)
			if got := CountRotatedSquares(forest); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
