package piscine

import "math"

func IterativeFactorial(nb int) int {
	if nb < 0 || nb*IterativeFactorial(nb-1) > math.MaxInt {
		return 0
	}

	if nb == 1 {
		return 1
	}

	return nb * IterativeFactorial(nb-1)
}
