package piscine

func ShoppingListSort(slice []string) []string {
	longest := 0
	s := make([]string, len(slice))

	for _, el := range slice {
		if len(el) > longest {
			longest = len(el)
		}
	}

	index := 0

	for i := 0; i < longest; i++ {
		for _, el := range slice {
			if len(el) == i {
				s[index] = el
				index++
			}
		}
	}
	return s
}
