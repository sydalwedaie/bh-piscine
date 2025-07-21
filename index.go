package piscine

func Index(s string, toFind string) int {
	// if toFind is empty, return 0
	if len(toFind) == 0 {
		return 0
	}

	// if a match is not found, `index` will never be reassigned
	index := -1

	for i := 0; i < len(s); i++ {
		if s[i] == toFind[0] {
			// index needs to be reset at the start of each iteration,
			// so that if a match was found down the line, `index` would
			// hold the starting index of the match.
			index = i

			// if `toFind` had only one char, we don't need the inner loop!
			if len(toFind) == 1 {
				break
			}

			// if the first chars match, and there are more chars in `toFind`
			// to check, start a one-to-one matching
			for j := 0; j < len(toFind); j++ {
				if s[i+j] != toFind[j] {
					index = -1
					break
				}
			}

			// if the inner loop finished without breaking, it means the match
			// was confirmed.
			if index != -1 {
				return index
			}
		}
	}

	// if the outer loop never ran, this would be `-1` from the original assignment.
	// if it did run, but failed the inner loop, it would still be `-1`.
	return index
}

/* Test cases

fmt.Println(piscine.Index("@|Tl|8G8}__3-", "|8"))
fmt.Println(piscine.Index("BwV6:/jwy,N0)", "wV6:/jw"))
fmt.Println(piscine.Index("Hello!", "l"))
fmt.Println(piscine.Index("Salut!", "alu"))
fmt.Println(piscine.Index("Ola!", "hOl"))

*/
