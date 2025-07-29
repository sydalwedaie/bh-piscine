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

// func printPoint(pnt Points) {
// 	x1 := pnt.x / 10
// 	x2 := pnt.x % 10
// 	y1 := pnt.y / 10
// 	y2 := pnt.y % 10

// 	stuff := []rune{'x', ' ', '=', ' ', rune(x1 + 48), rune(x2 + 48), ',', ' ', 'y', ' ', '=', ' ', rune(y1 + 48), rune(y2 + 48)}

// 	for _, item := range stuff {
// 		z01.PrintRune(item)
// 	}
// }

func main() {
	points := Points{}

	setPoint(&points)

	stuff := []rune{'x', ' ', '=', ' ', 52, 50, ',', ' ', 'y', ' ', '=', ' ', 50, 49}

	for _, item := range stuff {
		z01.PrintRune(item)
	}
}
