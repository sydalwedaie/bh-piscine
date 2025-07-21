package piscine

func ToLower(s string) string {
	sRunes := []rune(s)

	for i, r := range sRunes {
		if IsUpper(string(r)) {
			sRunes[i] = r + 32
		}
	}

	return string(sRunes)
}
