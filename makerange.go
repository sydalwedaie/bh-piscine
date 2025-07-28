package piscine

func MakeRange(min, max int) []int {
	var s []int
	if min >= max {
		return s
	}

	output := make([]int, max-min)

	for i := 0; i < max-min; i++ {
		output[i] = (max - min) + i
	}
	return output
}
