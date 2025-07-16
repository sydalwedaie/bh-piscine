package piscine

func BasicAtoi(s string) int {
	intRunes := []rune(s)
	output := 0

	for index, elem := range intRunes {
		if int(elem) == 0 {
			continue
		}
		// multiplier := int(math.Pow(10, float64(len(intRunes)-index-1)))
		multiplier := 1
		for i := 0; i < len(intRunes)-index-1; i++ {
			multiplier *= 10
		}
		output += (int(elem) - 48) * multiplier
	}
	return output
}
