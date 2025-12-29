package utils

func Filter[T any](items []T, filterFunction func(item T) bool) []T {
	var res []T

	for _, i := range items {
		if filterFunction(i) {
			res = append(res, i)
		}
	}

	return res
}
