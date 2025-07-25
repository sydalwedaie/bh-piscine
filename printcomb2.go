package piscine

import "github.com/01-edu/z01"

func printTowdigits() {
	for i := '0'; i <= '9'; i++ {
		for j := '0'; j <= '9'; j++ {
			z01.PrintRune(i)
			z01.PrintRune(j)
			z01.PrintRune(' ')
		}
	}
}

func PrintComb2() {
	printTowdigits()
}
