package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	params := os.Args[1:]

	for _, param := range params {
		for _, char := range param {

			z01.PrintRune(char)
		}
		z01.PrintRune('\n')
	}
}
