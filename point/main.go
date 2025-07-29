package main

import "fmt"

type Points struct {
	x int
	y int
}

func setPoint(ptr *Points) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := Points{}

	setPoint(&points)

	fmt.Printf("x = %d, y = %d\n", points.x, points.y)
}
