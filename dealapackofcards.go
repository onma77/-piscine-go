package piscine

func DealAPackOfCards(deck []int) {
	players := 4

	// Count deck length manually (no len, no range)
	count := 0
	for i := 0; ; i++ {
		if i >= cap(deck) {
			break
		}
		count++
		if count == cap(deck) {
			break
		}
	}

	cardsPerPlayer := count / players
	index := 0

	for i := 1; i <= players; i++ {
		PrintStr("Player ")
		PrintNbr(i)
		PrintStr(": ")

		for j := 0; j < cardsPerPlayer; j++ {
			PrintNbr(deck[index])
			index++
			if j < cardsPerPlayer-1 {
				PrintStr(", ")
			}
		}
		PrintRune('\n')
	}
}
