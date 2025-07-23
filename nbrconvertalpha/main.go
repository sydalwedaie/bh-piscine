package main

import (
	"os"

	"github.com/01-edu/z01"
)

func atoi(s string) int {
	intRunes := []rune(s)
	sign := 1
	output := 0

	for index, elem := range intRunes {
		if elem == 43 && index == 0 {
			continue
		} else if elem == 45 && index == 0 {
			sign = -1
			continue
		}
		if elem < 48 || elem > 57 {
			return 0
		} else if int(elem) == 0 {
			continue
		}

		multiplier := 1
		for i := 0; i < len(intRunes)-index-1; i++ {
			multiplier *= 10
		}
		output += (int(elem) - 48) * multiplier * sign
	}
	return output
}

func main() {
	args := os.Args

	if len(args) > 1 {
		asciiValueDiff := 96
		args = os.Args[1:]

		if args[0] == "--upper" {
			asciiValueDiff = 64
			args = args[1:]
		}

		for _, arg := range args {
			alphaIndex := atoi(arg)

			if alphaIndex < 1 || alphaIndex > 26 {
				z01.PrintRune(' ')
			} else {
				z01.PrintRune(rune((alphaIndex + asciiValueDiff)))
			}
		}

	}

	z01.PrintRune('\n')
}
