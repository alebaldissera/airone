package utils

func IgnoreError[T any](obj T, _ error) T {
	return obj
}
