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

func itoa(n int) string {
	if n%10 == n {
		return string(rune(n + 48))
	}

	rightMostDigit := n % 10
	remainingDigits := n / 10

	return itoa(remainingDigits) + string(rune(rightMostDigit+48))
}

func printPoint(point rune, value int) {
	z01.PrintRune(point)
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	valueStr := itoa(value)

	for _, c := range valueStr {
		z01.PrintRune(c)
	}
}

func main() {
	points := Points{}

	setPoint(&points)

	printPoint('x', points.x)
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printPoint('y', points.y)

}
