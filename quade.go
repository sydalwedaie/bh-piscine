package piscine

import "fmt"

func QuadE(x, y int) {
	if x < 0 || y < 0 {
		fmt.Print("")
	} else {
		drawRows(x, y, "A", "C", "C", "A", "B", "B", " ")
	}
}
