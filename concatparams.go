package piscine

func ConcatParams(args []string) string {
	output := ""

	for i := 0; i < len(args); i++ {
		output += args[i]
		if i < len(args)-1 {
			output += "\n"
		}
	}
	return output
}
