package piscine

import (
	"math"
)

func BasicAtoi(s string) int {
	intRunes := []rune(s)
	currentPlace := len(intRunes)
	output := 0

	for _, elem := range intRunes {
		if int(elem) == 0 {
			continue
		}
		multiplier := int(math.Pow(10, float64(currentPlace-1)))
		output += (int(elem) - 48) * multiplier
		currentPlace--
	}
	return output
}
