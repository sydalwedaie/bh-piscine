package piscine

func Index(s string, toFind string) int {
	if len(toFind) == 0 {
		return -1
	}
	for i := 0; i < len(s); i++ {
		if s[i] == toFind[0] {
			for j := 1; j < len(toFind); j++ {
				if s[i+j] != toFind[j] {
					break
				}
			}
			return i
		}
	}
	return -1
}
