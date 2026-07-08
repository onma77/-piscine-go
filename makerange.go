package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	size := max - min
	result := make([]int, size)
	for p := 0; p < size; p++ {
		result[p] = min + p
	}
	return result
}
