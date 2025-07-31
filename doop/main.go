package main

import (
	"fmt"
	"os"
	"strconv"

	"piscine"
)

func main() {
	args := os.Args[1:]
	if len(args) != 3 {
		return
	}

	isValidOperator := args[1] == "+" ||
		args[1] == "-" ||
		args[1] == "*" ||
		args[1] == "/" ||
		args[1] == "%"

	isValidInput := piscine.IsNumeric(args[0]) &&
		piscine.IsNumeric(args[2]) &&
		isValidOperator

	if !isValidInput {
		return
	}

	n1, _ := strconv.Atoi(args[0])
	n2, _ := strconv.Atoi(args[2])
	op := args[1]
	res := 0

	switch op {
	case "-":
		res = n1 - n2
	case "+":
		res = n1 + n2
	case "*":
		res = n1 * n2
	case "/":
		if n2 == 0 {
			fmt.Println("No division by 0")
			return
		}
		res = n1 / n2
	case "%":
		if n2 == 0 {
			fmt.Println("No modulo by 0")
			return
		}
		res = n1 % n2
	}

	fmt.Println(res)
}
