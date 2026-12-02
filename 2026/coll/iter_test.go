package coll

import (
	"slices"
	"strconv"
	"testing"
)

// A lot of this test code was shamelessly copied from the Go source code.
// https://cs.opensource.google/go/go/+/refs/tags/go1.27.4:src/slices/iter_test.go

func TestIter(t *testing.T) {
	for size := range 10 {
		var s []int
		for i := range size {
			s = append(s, i)
		}

		want := 0
		count := 0
		for got := range Iter(s) {
			if got != want {
				t.Errorf("iteration %d: got %d, want %d", count, got, want)
			}
			want++
			count++
		}
		if count != size {
			t.Errorf("got %d values, want %d", count, size)
		}
	}
}

var testIterator = Iterator[int](func(yield func(int) bool) {
	for i := range 5 {
		if !yield(i) {
			return
		}
	}
})

func TestCollect(t *testing.T) {
	want := []int{0, 1, 2, 3, 4}
	got := testIterator.Collect()

	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMap(t *testing.T) {
	t.Run("transforms without changing type", func(t *testing.T) {
		double := func(x int) int {
			return 2 * x
		}

		idx := 0
		want := double(idx)
		for got := range testIterator.Map(double) {
			if got != want {
				t.Errorf("index %d: got %d, want %d", idx, got, want)
			}
			idx++
			want = double(idx)
		}
	})

	t.Run("transforms with type change", func(t *testing.T) {
		idx := 0
		want := strconv.Itoa(idx)
		for got := range testIterator.Map(strconv.Itoa) {
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
			idx++
			want = strconv.Itoa(idx)
		}
	})
}
