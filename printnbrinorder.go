package piscine

import "github.com/01-edu/z01"

func convertIntToSlice(n int) []int {
	digits := []int{}

	if n == 0 {
		digits = []int{0}
	}

	for n > 0 {
		rightMost := n % 10
		digits = append(digits, rightMost)
		n = (n - rightMost) / 10
	}
	return digits
}

func sortDigits(digits []int) []int {
	if len(digits) == 1 {
		return digits
	}

	smallestDigitIndex := 0

	for i, d := range digits {
		if d < digits[smallestDigitIndex] {
			smallestDigitIndex = i
		}
	}

	smallestDigitSlice := []int{digits[smallestDigitIndex]}
	remainingDigits := append(digits[:smallestDigitIndex], digits[smallestDigitIndex+1:]...)
	return append(smallestDigitSlice, sortDigits(remainingDigits)...)
}

func PrintNbrInOrder(n int) {
	digits := convertIntToSlice(n)
	sortedDigits := sortDigits(digits)

	for _, d := range sortedDigits {
		z01.PrintRune(rune(d) + 48)
	}
}
