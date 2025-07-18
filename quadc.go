package piscine

import "fmt"

func QuadC(x, y int) {
	if x < 0 || y < 0 {
		fmt.Print("")
	} else {
		drawRows(x, y, "A", "A", "C", "C", "B", "B", " ")
	}
}
