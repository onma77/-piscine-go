package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	if n < 0 {
		return
	}

	// Count frequency of each digit
	count := [10]int{}
	temp := n
	for temp > 0 {
		digit := temp % 10
		count[digit]++
		temp /= 10
	}

	// Print digits in ascending order
	for digit := 0; digit <= 9; digit++ {
		for i := 0; i < count[digit]; i++ {
			z01.PrintRune(rune(digit) + '0')
		}
	}
}
