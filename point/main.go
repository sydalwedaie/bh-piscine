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

func printPoint(pnt Points) {
	stuff := []rune{'x', ' ', '=', ' ', '4', '2', ',', ' ', 'y', ' ', '=', ' ', '2', '1'}

	for _, item := range stuff {
		z01.PrintRune(item)
	}
}

func main() {
	points := Points{}

	setPoint(&points)

	printPoint(points)
}
