package piscine

func ToUpper(s string) string {
	sRunes := []rune(s)

	for i, r := range sRunes {
		if IsLower(string(r)) {
			sRunes[i] = r - 32
		}
	}

	return string(sRunes)
}
