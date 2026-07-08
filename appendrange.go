package piscine

func AppendRange(min, max int) []int {
	if min >= max {
		return nil
	}
	result := []int{}

	for p := min; p < max; p++ {
		result = append(result, p)
	}

	return result
}
