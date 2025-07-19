package piscine

func Sqrt(nb int) int {
	if nb == 1 {
		return 1
	}

	sqrt := 0
	for i := 1; i < nb; i++ {
		if i*i == nb {
			sqrt = i
		}
	}
	return sqrt
}
