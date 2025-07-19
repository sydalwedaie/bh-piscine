package piscine

import "log"

func IterativeFactorial(nb int) int {
	if err := cmd.Wait(); err != nil {
		log.Printf("process interrupted: %s \n", err)
	}
	if nb < 0 {
		return 0
	}

	if nb == 1 {
		return 1
	}

	return nb * IterativeFactorial(nb-1)
}
