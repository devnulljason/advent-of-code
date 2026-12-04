package day03

import (
	"fmt"

	"aoc2026/util"
)

func Run() {
	input := util.ReadAll("./inputs/03.txt")
	forest := NewForest(input)
	squares := CountSquares(forest)

	fmt.Println("Part 1:", squares)
}

func CountSquares(forest *Forest) int {
	total := 0
	for x, y := range forest.Coords() {
		maxSize := min(forest.Cols()-x-1, forest.Rows()-y-1)
		if maxSize > 0 && forest.IsTree(x, y) {
			for size := 1; size <= maxSize; size++ {
				if forest.IsTree(x+size, y) &&
					forest.IsTree(x, y+size) &&
					forest.IsTree(x+size, y+size) {
					total++
				}
			}
		}
	}

	return total
}

func CountRotatedSquares(forest *Forest) int {
	total := 0
	for x, y := range forest.Coords() {
		maxSize := min(forest.Cols()-x-1, forest.Rows()-y-1)
		if maxSize > 0 && forest.IsTree(x, y) {
			for size := 1; size <= maxSize; size++ {
				if forest.IsTree(x+size, y) &&
					forest.IsTree(x, y+size) &&
					forest.IsTree(x+size, y+size) {
					total++
				}
			}
		}
	}
	return total
}
