package piscine

func TrimAtoi(s string) int {
	sTrimmed := ""
	for _, c := range s {
		// check if c is a dash before any number, or if it's a number
		if (len(sTrimmed) == 0 && c == 45) || IsNumeric(string(c)) {
			sTrimmed += string(c)
		}
	}

	return Atoi(sTrimmed)
}
