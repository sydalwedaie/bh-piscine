package main

import (
	"os"
	"piscine"

	"github.com/01-edu/z01"
)

func main() {
	asciiValueDiff := 96
	args := os.Args[1:]

	if args[0] == "--upper" {
		asciiValueDiff = 64
		args = args[1:]
	}

	for _, arg := range args {
		alphaIndex := piscine.Atoi(arg)

		if alphaIndex < 1 || alphaIndex > 26 {
			z01.PrintRune(' ')
		} else {
			z01.PrintRune(rune((alphaIndex + asciiValueDiff)))
		}
	}

	z01.PrintRune('\n')
}
