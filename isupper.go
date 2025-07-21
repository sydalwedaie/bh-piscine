package piscine

func IsUpper(s string) bool {
	sRunes := []rune(s)

	for _, r := range sRunes {
		if r < 65 || r > 90 {
			return false
		}
	}

	return true
}
