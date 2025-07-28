package piscine

func SplitWhiteSpaces(s string) []string {
	words := []string{}
	word := ""

	for i, char := range s {
		if char < 33 || i == len(s)-1 {
			words = append(words, word)
			word = ""
		} else {
			word += string(char)
		}
	}

	return words
}
