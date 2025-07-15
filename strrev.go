package piscine

func StrRev(s string) string {
	charSlice := []rune(s)
	reversed := []rune{}

	for i := len(charSlice) - 1; i > -1; i-- {
		reversed = append(reversed, charSlice[i])
	}
	return string(reversed)
}
