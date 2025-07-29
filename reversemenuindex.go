package piscine

func ReverseMenuIndex(menu []string) []string {
	s := make([]string, len(menu))

	for i, item := range menu {
		s[len(menu)-1-i] = item
	}
	return s
}
