package piscine

func Rot14(s string) string {
	result := ""

	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			newChar := ((r - 'a' + 14) % 26) + 'a'
			result += string(newChar)
		} else if r >= 'A' && r <= 'Z' {
			newChar := ((r - 'A' + 14) % 26) + 'A'
			result += string(newChar)
		} else {
			result += string(r)
		}
	}

	return result
}
