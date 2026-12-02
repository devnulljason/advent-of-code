package main

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
)

type freq struct {
	ID, Count int
}

func freqSort(items []string) []int {
	totals := make(map[string]freq)

	for _, item := range items {
		if curr, ok := totals[item]; ok {
			curr.Count += 1
			totals[item] = curr
		} else {
			id, err := strconv.Atoi(item)
			handleErr(err)
			totals[item] = freq{ID: id, Count: 1}
		}
	}

	sortedTotals := slices.SortedFunc(maps.Values(totals), func(a, b freq) int {
		return a.Count - b.Count
	})

	ids := make([]int, len(sortedTotals))
	for i, item := range sortedTotals {
		ids[i] = item.ID
	}

	return ids
}

func maxProduct(ids []int) int {
	product := 1
	for _, n := range ids[len(ids)-3:] {
		product *= n
	}
	return product
}

func minProduct(ids []int) int {
	product := 1
	for _, n := range ids[:3] {
		product *= n
	}
	return product
}

func dayOne() {
	freqs := freqSort(readAll("./inputs/01.txt"))

	fmt.Println("Part 1:", maxProduct(freqs))
	fmt.Println("Part 2:", minProduct(freqs))
}
