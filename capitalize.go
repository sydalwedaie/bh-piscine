package piscine

func Capitalize(s string) string {
	output := ""

	for i, c := range s {

		if i == 0 {
			output += ToUpper(string(c))
		} else if !IsAlpha(string(s[i-1])) {
			output += ToUpper(string(c))
		} else {
			output += string(c)
		}
	}

	return string(output)
}
