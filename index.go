package piscine

func Index(s string, toFind string) int {
	if len(toFind) == 0 {
		return 0
	}

	index := -1

	for i := 0; i < len(s); i++ {
		if s[i] == toFind[0] {
			index = i
			if len(toFind) == 1 {
				break
			}
			for j := 1; j < len(toFind); j++ {
				if s[i+j] != toFind[j] {
					index = -1
					break
				}
			}
		}
	}

	return index
}
