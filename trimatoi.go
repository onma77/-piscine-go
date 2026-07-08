package piscine

func TrimAtoi(s string) int {
	result := 0
	sign := 1
	foundDigit := false
	signFound := false

	for _, char := range s {
		if char == '-' && !foundDigit && !signFound {
			sign = -1
			signFound = true
		} else if char == '+' && !foundDigit && !signFound {
			signFound = true
		} else if char >= '0' && char <= '9' {
			foundDigit = true
			result = result*10 + int(char-'0')
		}
	}

	return result * sign
}
