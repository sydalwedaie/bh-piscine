package piscine

func RecursiveFactorial(nb int) int {
	if nb < 0 {
		return 0
	}

	if nb == 0 || nb == 1 {
		return 1
	}

	prevFactorial := RecursiveFactorial(nb - 1)

	if prevFactorial == 0 {
		return 0
	}

	if prevFactorial > (1<<63-1)/(nb) {
		return 0
	}

	return nb * prevFactorial
}
