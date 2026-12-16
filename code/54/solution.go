package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

// Category followed by ranks in tie-breaking order.
func score(hand []string) []int {
	var counts [15]int
	flush := true
	for _, card := range hand {
		counts[strings.IndexByte("23456789TJQKA", card[0])+2]++
		flush = flush && card[1] == hand[0][1]
	}

	// Larger groups come first. Break equal group sizes by descending rank.
	key := make([]int, 1, 6)
	for size := 4; size >= 1; size-- {
		for rank := 14; rank >= 2; rank-- {
			if counts[rank] == size {
				key = append(key, rank)
			}
		}
	}

	if len(key) == 6 && key[1] == 14 && key[2] == 5 {
		key = []int{0, 5, 4, 3, 2, 1} // Ace-low straight
	}
	straight := len(key) == 6 && key[1]-key[5] == 4
	first, second := counts[key[1]], counts[key[2]]
	switch {
	case straight && flush:
		key[0] = 8
	case first == 4:
		key[0] = 7
	case first == 3 && second == 2:
		key[0] = 6
	case flush:
		key[0] = 5
	case straight:
		key[0] = 4
	case first == 3:
		key[0] = 3
	case first == 2 && second == 2:
		key[0] = 2
	case first == 2:
		key[0] = 1
	}
	return key
}

func main() {
	file, err := os.Open("in")
	if os.IsNotExist(err) {
		file, err = os.Open("code/54/in")
	}
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	wins := 0
	input := bufio.NewScanner(file)
	for input.Scan() {
		cards := strings.Fields(input.Text())
		if len(cards) != 10 {
			log.Fatal("expected 10 cards per deal")
		}
		if slices.Compare(score(cards[:5]), score(cards[5:])) > 0 {
			wins++
		}
	}
	if err := input.Err(); err != nil {
		log.Fatal(err)
	}
	fmt.Println(wins)
}
