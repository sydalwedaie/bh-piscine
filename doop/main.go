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

	MAX_NEG_INT := -9223372036854775808
	MAX_POS_INT := 9223372036854775807

	switch op {
	case "-":
		if n1 < n2+MAX_NEG_INT {
			return
		}
		res = n1 - n2
	case "+":
		if n1 > MAX_POS_INT-n2 {
			return
		}
		res = n1 + n2
	case "*":
		if n1 > MAX_POS_INT/n2 || n1 < MAX_NEG_INT/n2 {
			return
		}
		res = n1 * n2
	case "/":
		if n2 == 0 {
			fmt.Println("No division by 0")
			return
		} else if n1 > MAX_POS_INT*n2 || n1 < MAX_NEG_INT*n2 {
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
