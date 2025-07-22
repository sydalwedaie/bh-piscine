package piscine

func Join(strs []string, sep string) string {
	output := ""

	for i, s := range strs {
		output += s

		if i != len(strs)-1 {
			output += sep
		}
	}

	return output
}
