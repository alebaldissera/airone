package utils

func If[T any](cond bool, vtrue, vfalse T) T {
	if cond {
		return vtrue
	}

	return vfalse
}

func IfEval[T any](cond bool, evalTrue, evalFalse func() T) T {
	if cond {
		return evalTrue()
	}

	return evalFalse()
}
