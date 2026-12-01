package main

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
)

func main() {
	type freq struct {
		ID, Freq int
	}
	freqs := make(map[string]freq)

	for _, line := range readAll("./inputs/01.txt") {
		if entry, ok := freqs[line]; ok {
			entry.Freq += 1
			freqs[line] = entry
		} else {
			num, err := strconv.Atoi(line)
			handleErr(err)
			freqs[line] = freq{ID: num, Freq: 1}
		}
	}

	sorted := slices.SortedFunc(maps.Values(freqs), func(a, b freq) int {
		return a.Freq - b.Freq
	})

	maxProduct := 1
	for _, item := range sorted[len(sorted)-3:] {
		maxProduct *= item.ID
	}

	minProduct := 1
	for _, item := range sorted[:3] {
		minProduct *= item.ID
	}

	fmt.Println("Part 1:", maxProduct)
	fmt.Println("Part 2:", minProduct)
}
