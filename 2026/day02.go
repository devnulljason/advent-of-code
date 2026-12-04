package main

import (
	"fmt"
	"slices"

	"aoc2026/util"
)

var pos = map[rune]int{
	'r': 6, // this makes part 2 much easier
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func simpleDistance(prog string) int {
	dist := 0
	start := 'r'
	for _, end := range prog {
		dist += ((5 + pos[end] - pos[start]) % 6) + 1
		start = end
	}
	return dist
}

func optimalDistance(prog string) int {
	opt := []rune(prog)
	slices.SortFunc(opt, func(a, b rune) int {
		return pos[b] - pos[a]
	})
	return simpleDistance(string(opt))
}

func dayTwo() {
	input := util.ReadAll("./inputs/02.txt")[0]
	fmt.Println("Part 1:", simpleDistance(input))
	fmt.Println("Part 2:", optimalDistance(input))
}
