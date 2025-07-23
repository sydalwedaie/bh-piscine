package main

import (
	"fmt"
	"os"

	"github.com/01-edu/z01"
)

func getInsertValue(insert string) string {
	indexOfEq := 0
	for i, c := range insert {
		if c == '=' {
			indexOfEq = i
		}
	}
	return insert[indexOfEq+1:]
}

func sortElems(elems []rune) []rune {
	if len(elems) == 1 {
		return elems
	}

	smallestElemIndex := 0

	for i, d := range elems {
		if d < elems[smallestElemIndex] {
			smallestElemIndex = i
		}
	}

	smallestElemSlice := []rune{elems[smallestElemIndex]}
	remainingElems := append(elems[:smallestElemIndex], elems[smallestElemIndex+1:]...)
	return append(smallestElemSlice, sortElems(remainingElems)...)
}

func printHelp() {
	flags := []string{"--insert", "--order"}
	shortFlags := []string{"-i", "-o"}
	descriptions := []string{
		"This flag inserts the string into the string passed as argument.",
		"This flag will behave like a boolean, if it is called it will order the argument.",
	}

	for i, flag := range flags {
		fmt.Println(flag)
		fmt.Println("  " + shortFlags[i])
		fmt.Println("\t " + descriptions[i])
	}
}

func isInsert(arg string) bool {
	for _, c := range arg {
		if c == '=' {
			return true
		}
	}

	return false
}

func main() {
	args := os.Args
	help := false
	order := false
	insert := ""
	string := ""

	for i, arg := range args {
		if arg == "--help" || arg == "-h" || len(args) == 1 {
			help = true
		} else if arg == "--order" || arg == "-o" {
			order = true
		} else if isInsert(arg) {
			insert = getInsertValue(args[i])
		} else {
			string = args[i]
		}
	}

	string = string + insert

	if help {
		printHelp()
	} else if order {
		stringSlice := []rune(string)
		sorted := sortElems(stringSlice)

		for _, r := range sorted {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
	} else {
		fmt.Println(string)
	}
}
