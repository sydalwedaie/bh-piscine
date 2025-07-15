package piscine

func StrLen(s string) int {
  charSlice := []rune(s)
  return len(charSlice)
}