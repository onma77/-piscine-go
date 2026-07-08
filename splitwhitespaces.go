package piscine

func SplitWhiteSpaces(s string) []string {
	var result []string
	var currentWord string

	for _, letter := range s {
		if letter == ' ' || letter == '\t' || letter == '\n' {
			if currentWord != "" {
				result = append(result, currentWord)
				currentWord = ""
			}
		} else {
			currentWord = currentWord + string(letter)
		}
	}

	if currentWord != "" {
		result = append(result, currentWord)
	}

	return result
}
