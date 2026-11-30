package chanutil

func TrySend[T any](c chan T, elem T) bool {
	select {
	case c <- elem:
		return true
	default:
		return false
	}
}
