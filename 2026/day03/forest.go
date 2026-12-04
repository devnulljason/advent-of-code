package day03

import (
	"iter"
	"slices"
	"strings"
)

const tree = '#'

type Forest struct {
	data       []rune
	rows, cols int
}

func NewForest(in []string) *Forest {
	cols := len(in[0])
	data := make([]rune, 0, cols*cols)

	var rows int
	for _, line := range in {
		rows++
		for _, c := range line {
			data = append(data, c)
		}
	}

	return &Forest{
		rows: rows,
		cols: cols,
		data: slices.Clip(data),
	}
}

func (f Forest) Coords() iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for x := range f.cols {
			for y := range f.rows {
				if !yield(x, y) {
					return
				}
			}
		}
	}
}

func (f Forest) GridSquare(x, y int) rune {
	idx := f.internalIdx(x, y)
	return f.data[idx]
}

func (f Forest) Rows() int {
	return f.rows
}

func (f Forest) IsTree(x, y int) bool {
	return f.GridSquare(x, y) == tree
}

func (f Forest) String() string {
	var s strings.Builder
	for x := range f.cols {
		for y := range f.rows {
			s.WriteRune(f.GridSquare(x, y))
		}
		s.WriteString("\n")
	}

	return strings.TrimSpace(s.String())
}

func (f Forest) Cols() int {
	return f.cols
}

func (f Forest) internalIdx(x, y int) int {
	return x*f.cols + y
}
