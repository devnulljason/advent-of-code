package coll

import (
	"iter"
	"slices"
)

type Iterator[T any] iter.Seq[T]

func Iter[Slice ~[]T, T any](s Slice) Iterator[T] {
	return Iterator[T](slices.Values(s))
}

func (it Iterator[T]) Collect() []T {
	return slices.Collect(iter.Seq[T](it))
}

func (it Iterator[T]) Map[U any](transform func(T) U) Iterator[U] {
	return func(yield func(U) bool) {
		for t := range it {
			u := transform(t)
			if !yield(u) {
				return
			}
		}
	}
}
