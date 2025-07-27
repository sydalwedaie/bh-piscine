package piscine

func AppendRange(min, max int) []int {
	if min >= max {
		return []int
	}
	output := []int{}
	for i := min; i < max; i++ {
		output = append(output, i)
	}
	return output
}
