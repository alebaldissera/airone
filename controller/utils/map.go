package utils

func Map[T any, R any](l []T, mapFunction func(e T) R) []R {
	var res []R

	for _, e := range l {
		res = append(res, mapFunction(e))
	}

	return res
}
