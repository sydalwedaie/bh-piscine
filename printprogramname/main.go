package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	programName := os.Args[0]

	for i, c := range programName {
		if i == 0 || i == 1 {
			continue
		}
		z01.PrintRune(c)
	}
	z01.PrintRune('\n')
}
