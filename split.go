package piscine

func includes(list []int, item int) bool {
	for _, elem := range list {
		if elem == item {
			return true
		}
	}
	return false
}

func Split(s, sep string) []string {
	sepIndexes := []int{}

	for i := 0; i < len(s); i++ {
		if i+len(sep) > len(s) {
			break
		}
		if s[i:i+len(sep)] == sep {
			sepIndexes = append(sepIndexes, i)
		}
	}

	output := make([]string, len(sepIndexes)+1)
	count := 0

	for i := 0; i < len(s); i++ {
		if includes(sepIndexes, i) {
			count++
			i += len(sep) - 1
		} else {
			output[count] += string(s[i])
		}
	}

	return output
}
