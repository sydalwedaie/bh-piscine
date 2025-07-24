package main

import (
	"os"

	"github.com/01-edu/z01"
)

func isVowel(letter rune) bool {

	vowels := []rune{'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U'}
	for _, v := range vowels {
		if letter == v {
			return true
		}
	}
	return false
}

func main() {
	args := os.Args[1:]

	vowelsInArgs := []rune{}

	for _, arg := range args {
		for _, c := range arg {
			if isVowel(c) {

				vowelsInArgs = append(vowelsInArgs, c)
			}

		}
	}

	vowelCount := 0

	for i, arg := range args {
		for _, c := range arg {
			if isVowel(c) {
				z01.PrintRune(vowelsInArgs[len(vowelsInArgs)-1-vowelCount])
				vowelCount++
			} else {
				z01.PrintRune(c)
			}
		}
		if i != len(args)-1 {
			z01.PrintRune(' ')
		}
	}

	z01.PrintRune('\n')

}
