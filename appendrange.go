package piscine

func AppendRange(min, max int) []int {
	output := []int{}
	for i := min; i < max; i++ {
		output = append(output, i)
	}
	return output
}
