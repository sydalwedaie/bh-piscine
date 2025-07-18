package piscine

import "fmt"

func QuadD(x, y int) {
	if x < 0 || y < 0 {
		fmt.Print("")
	} else {
		drawRows(x, y, "A", "C", "A", "C", "B", "B", " ")
	}
}
