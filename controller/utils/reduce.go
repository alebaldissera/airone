package utils

func Reduce[AccumulatorType any, T any](items []T, accumulator func(accumulator AccumulatorType, item T) AccumulatorType, init AccumulatorType) AccumulatorType {
	for _, item := range items {
		init = accumulator(init, item)
	}

	return init
}
