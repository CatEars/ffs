package functional

import "iter"

func Filter[T any](filter func(elem T) bool, seq []T) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, entry := range seq {
			if filter(entry) && !yield(entry) {
				return
			}
		}
	}
}
