package piscine

func toLower(s string) string {
	sRunes := []rune(s)

	for i, r := range sRunes {
		if isUpper(string(r)) {
			sRunes[i] = r + 32
		}
	}

	return string(sRunes)
}

func toUpper(s string) string {
	sRunes := []rune(s)

	for i, r := range sRunes {
		if isLower(string(r)) {
			sRunes[i] = r - 32
		}
	}

	return string(sRunes)
}

func isAlpha(s string) bool {
	sRunes := []rune(s)

	for _, r := range sRunes {
		isNum := r >= 48 && r <= 57

		if !isNum && !isLower(string(r)) && !isUpper(string(r)) {
			return false
		}
	}

	return true
}

func isLower(s string) bool {
	sRunes := []rune(s)

	for _, r := range sRunes {
		if r < 97 || r > 122 {
			return false
		}
	}

	return true
}

func isUpper(s string) bool {
	sRunes := []rune(s)

	for _, r := range sRunes {
		if r < 65 || r > 90 {
			return false
		}
	}

	return true
}

func Capitalize(s string) string {
	output := ""

	for i, c := range s {

		if i == 0 {
			output += toUpper(string(c))
		} else if !isAlpha(string(s[i-1])) {
			output += toUpper(string(c))
		} else {
			output += toLower(string(c))
		}
	}

	return string(output)
}
