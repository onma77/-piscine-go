package piscine

func PodiumPosition(podium [][]string) [][]string {
	n := len(podium)
	result := podium[:]

	for i := 0; i < n/2; i++ {
		result[i], result[n-1-i] = result[n-1-i], result[i]
	}

	return result
}
