package piscine

import "github.com/01-edu/z01"

func PrintStr(s string) {
	charSlice := []rune(s)

	for _, char := range charSlice {
		z01.PrintRune(char)
	}
}
