package piscine

import "fmt"

func Index(s string, toFind string) int {
	if len(toFind) == 0 {
		return 0
	}

	matchFound := true
	index := 0

	for i := 0; i < len(s); i++ {
		matchFound = true
		if s[i] == toFind[0] {
			index = i
			fmt.Printf("match found at index %v\n", i)
			for j := 1; j < len(toFind); j++ {
				fmt.Printf("looping inside from index %v\n", i+j)
				if s[i+j] != toFind[j] {
					fmt.Println("mismatch found :(")
					matchFound = false
					break
				}
			}
		}
	}

	if matchFound {
		return index
	} else {
		return -1
	}
}
