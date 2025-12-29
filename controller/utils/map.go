package utils

import "sync"

func Map[T any, R any](l []T, mapFunction func(e T) R) []R {
	var res []R

	for _, e := range l {
		res = append(res, mapFunction(e))
	}

	return res
}

func ParallelMap[T any, R any](l []T, mapFunction func(e T) R) []R {
	res := make([]R, len(l))

	var wg sync.WaitGroup
	wg.Add(len(l))
	for i, e := range l {
		go func() {
			defer wg.Done()
			res[i] = mapFunction(e)
		}()
	}
	wg.Wait()

	return res
}
