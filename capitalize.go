package piscine

func toUpper(s string) string {
	sRunes := []rune(s)

	for i, r := range sRunes {
		if IsLower(string(r)) {
			sRunes[i] = r - 32
		}
	}

	return string(sRunes)
}

func isAlpha(s string) bool {
	sRunes := []rune(s)

	for _, r := range sRunes {
		isNum := r >= 48 && r <= 57

		if !isNum && !IsLower(string(r)) && !IsUpper(string(r)) {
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
			output += string(c)
		}
	}

	return string(output)
}
