package piscine

func IsLower(s string) bool {
	sRunes := []rune(s)

	for _, r := range sRunes {
		if r < 97 || r > 122 {
			return false
		}
	}

	return true
}
