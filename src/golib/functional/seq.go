package functional

import "iter"

func Any[T any](predicate func(T) bool, seq iter.Seq[T]) bool {
	for elem := range seq {
		if predicate(elem) {
			return true
		}
	}
	return false
}

func All[T any](predicate func(T) bool, seq iter.Seq[T]) bool {
	for elem := range seq {
		if !predicate(elem) {
			return false
		}
	}
	return true
}

func Has[T comparable](val T, seq iter.Seq[T]) bool {
	for elem := range seq {
		if elem == val {
			return true
		}
	}
	return false
}

func Single[T any](seq iter.Seq[T]) (T, bool) {
	for v := range seq {
		return v, true
	}
	var zero T
	return zero, false
}
