package piscine

import "fmt"

func drawLine(x int, edge1, edge2, space string) {
	for i := 0; i < x; i++ {
		if i == 0 {
			fmt.Print(edge1)
		} else if i == x-1 {
			fmt.Print(edge2)
		} else {
			fmt.Print(space)
		}
	}
	fmt.Print("\n")
}

func drawRows(x, y int, c1, c2, c3, c4, hb, vb, sp string) {
	for i := 0; i < y; i++ {
		if i == 0 {
			drawLine(x, c1, c2, hb)
		} else if i == y-1 {
			drawLine(x, c3, c4, hb)
		} else {
			drawLine(x, vb, vb, sp)
		}
	}
}

func QuadA(x, y int) {
	if x < 0 || y < 0 {
		fmt.Print("")
	} else {
		drawRows(x, y, "o", "o", "o", "o", "-", "|", " ")
	}
}
