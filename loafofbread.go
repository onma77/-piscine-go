package piscine

func LoafOfBread(str string) string {
	runes := []rune(str)

	total := 0
	for _, r := range runes {
		if r != ' ' {
			total++
		}
	}

	if total < 5 {
		return "Invalid Output\n"
	}

	result := []rune{}
	count := 0

	for i := 0; i < len(runes); i++ {
		r := runes[i]

		if r == ' ' {
			result = append(result, r)
			continue
		}

		result = append(result, r)
		count++

		if count == 5 {
			count = 0
			i++
		}
	}

	return string(result) + "\n"
}
