package piscine

func Index(s string, toFind string) int {
	if len(toFind) == 0 {
		return 0
	}

	matchFound := true
	index := 0

	for i := 0; i < len(s); i++ {
		matchFound = true
		if s[i] == toFind[0] {
			index = i
			for j := 1; j < len(toFind); j++ {
				if s[i+j] != toFind[j] {
					matchFound = false
					break
				}
			}
		}
	}

	if matchFound {
		return index
	} else {
		return -1
	}
}
