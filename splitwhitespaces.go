package piscine

func SplitWhiteSpaces(s string) []string {
	words := []string{}
	word := ""

	for i, char := range s {
		if char < 33 {
			words = append(words, word)
			word = ""
		} else if i == len(s)-1 {
			word += string(char)
			words = append(words, word)
		} else {
			word += string(char)
		}
	}

	return words
}
