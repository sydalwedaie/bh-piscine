package main

import "github.com/01-edu/z01"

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

	stuff := []rune{'x', ' ', '=', ' ', 52, 50, ',', ' ', 'y', ' ', '=', ' ', 50, 49, '\n'}

	for _, item := range stuff {
		z01.PrintRune(item)
	}
}
