package piscine

func isPrime(nb int) bool {
	if nb == 2 {
		return true
	}

	if nb < 2 || nb%2 == 0 {
		return false
	}

	for i := 3; i < nb; i += 2 {
		if nb%i == 0 {
			return false
		}
	}

	return true
}

func FindNextPrime(nb int) int {
	if isPrime(nb) {
		return nb
	}

	return FindNextPrime(nb + 1)
}
