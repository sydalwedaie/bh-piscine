package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) > 1 {
		fmt.Println("Too many arguments")
		return
	} else if len(args) == 0 {
		fmt.Println("File name missing")
		return
	}

	content, _ := os.ReadFile(args[0])

	fmt.Print(string(content))
}
