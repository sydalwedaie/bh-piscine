package piscine

import "fmt"

func QuadB(x, y int) {
	if x < 0 || y < 0 {
		fmt.Print("")
	} else {
		drawRows(x, y, "/", "\\", "\\", "/", "*", "*", " ")
	}
}
