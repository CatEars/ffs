package functional

func Lazy[T any](evaluator func() T) func() T {
	initialized := false
	var val T
	return func() T {
		if initialized {
			return val
		} else {
			val = evaluator()
			initialized = true
			return val
		}
	}
}
