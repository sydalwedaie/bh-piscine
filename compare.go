package piscine

func Compare(a, b string) int {
  length := len(a)
  
  if len(a) > len(b) {
    length = len(b)
  } 
  
  for i := 0; i < length; i++ {
    aRune := rune(a[i])
    bRune := rune(b[i])

    if aRune > bRune {
      return 1
    } else if aRune < bRune {
      return -1
    }
  }

  if len(a) > len(b) {
    return 1
  } else if len(a) < len(b) {
    return -1
  } else {
    return 0
  }
}