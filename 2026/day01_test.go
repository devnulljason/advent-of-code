package main

import (
	"slices"
	"testing"
)

func TestFreqSort(t *testing.T) {
	ids := []string{
		"57",
		"57",
		"55",
		"57",
		"76",
		"78",
		"57",
		"45",
		"43",
		"78",
		"43",
		"76",
		"43",
		"78",
		"57",
		"45",
		"57",
		"76",
		"43",
		"43",
		"76",
	}
	want := []int{
		55,
		45,
		78,
		76,
		43,
		57,
	}
	got := freqSort(ids)

	if !slices.Equal(want, got) {
		t.Errorf("wanted %v but got %v", want, got)
	}
}

func TestMaxProduct(t *testing.T) {
	ids := []int{
		55,
		45,
		78,
		76,
		43,
		57,
	}
	want := 186276
	got := maxProduct(ids)

	if got != want {
		t.Errorf("wanted %d but got %d", want, got)
	}
}

func TestMinProduct(t *testing.T) {
	ids := []int{
		55,
		45,
		78,
		76,
		43,
		57,
	}
	want := 193050
	got := minProduct(ids)

	if got != want {
		t.Errorf("wanted %d but got %d", want, got)
	}
}
