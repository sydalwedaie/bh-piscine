package piscine

func IsNumeric(s string) bool {
	sRunes := []rune(s)

	for _, r := range sRunes {
		if r < 48 || r > 57 {
			return false
		}
	}

	return true
}
