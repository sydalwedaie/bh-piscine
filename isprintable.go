package piscine

func IsPrintable(s string) bool {
	sRunes := []rune(s)

	for _, r := range sRunes {
		if r < 32 {
			return false
		}
	}
	return true
}
