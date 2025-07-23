package main

import (
	"os"

	"github.com/01-edu/z01"
)

func sortElems(elems []string) []string {
	if len(elems) == 1 {
		return elems
	}

	smallestElemIndex := 0

	for i, d := range elems {
		if d < elems[smallestElemIndex] {
			smallestElemIndex = i
		}
	}

	smallestElemSlice := []string{elems[smallestElemIndex]}
	remainingElems := append(elems[:smallestElemIndex], elems[smallestElemIndex+1:]...)
	return append(smallestElemSlice, sortElems(remainingElems)...)
}

func main() {
	params := os.Args[1:]
	sorted := sortElems(params)

	for _, param := range sorted {
		for _, char := range param {
			z01.PrintRune(char)
		}
		z01.PrintRune('\n')
	}
}
