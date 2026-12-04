package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"aoc2026/coll"
	"aoc2026/util"
)

type freq struct {
	ID, Count int
}

func sortAsc(a, b freq) int {
	return cmp.Compare(a.Count, b.Count)
}

func freqSort(items []string) []int {
	totals := make(map[string]freq)

	for _, item := range items {
		if curr, ok := totals[item]; ok {
			curr.Count += 1
			totals[item] = curr
		} else {
			id, err := strconv.Atoi(item)
			util.HandleErr(err)
			totals[item] = freq{ID: id, Count: 1}
		}
	}

	sortedFreqs := slices.SortedFunc(maps.Values(totals), sortAsc)
	ids := coll.
		Iter(sortedFreqs).
		Map(func(f freq) int { return f.ID }).
		Collect()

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
	freqs := freqSort(util.ReadAll("./inputs/01.txt"))

	fmt.Println("Part 1:", maxProduct(freqs))
	fmt.Println("Part 2:", minProduct(freqs))
}
