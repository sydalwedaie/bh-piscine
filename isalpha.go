package piscine

func IsAlpha(s string) bool {
	sRunes := []rune(s)

	for _, r := range sRunes {
		isNum := r >= 48 && r <= 57

		if !isNum && !IsLower(string(r)) && !IsUpper(string(r)) {
			return false
		}
	}

	return true
}
