package piscine

func AppendRange(min, max int) []int {
	var s []int
	if min >= max {
		return s
	}
	output := []int{}
	for i := min; i < max; i++ {
		output = append(output, i)
	}
	return output
}
