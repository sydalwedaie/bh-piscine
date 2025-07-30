package piscine

func Map(f func(int) bool, a []int) []bool {
	output := make([]bool, len(a))

	for i, elem := range a {
		output[i] = f(elem)
	}

	return output
}
