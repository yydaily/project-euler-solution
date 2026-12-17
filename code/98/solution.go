package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

// Each byte stores the first position of a character in source.
func positions(source, target string) string {
	order := make([]byte, len(target))
	for i := range target {
		order[i] = byte(strings.IndexByte(source, target[i]))
	}
	return string(order)
}

func main() {
	input, err := os.Open("in")
	if err != nil {
		input, err = os.Open("code/98/in")
	}
	if err != nil {
		panic(err)
	}
	defer input.Close()
	words, err := csv.NewReader(input).Read()
	if err != nil {
		panic(err)
	}

	groups := make(map[string][]string)
	orders := make(map[string][]string)
	longest := 0
	for _, word := range words {
		letters := []byte(word)
		slices.Sort(letters)
		key := string(letters)
		for _, first := range groups[key] {
			if first != word {
				pattern := positions(first, first)
				orders[pattern] = append(orders[pattern], positions(first, word))
				longest = max(longest, len(word))
			}
		}
		groups[key] = append(groups[key], word)
	}

	limit, best := 1, 0
	for i := 0; i < longest; i++ {
		limit *= 10
	}
	for root := 1; root*root < limit; root++ {
		square := root * root
		digits := strconv.Itoa(square)
		for _, order := range orders[positions(digits, digits)] {
			if digits[order[0]] == '0' {
				continue
			}
			other := 0
			for i := range order {
				other = 10*other + int(digits[order[i]]-'0')
			}
			r := int(math.Sqrt(float64(other)))
			if r*r == other {
				best = max(best, square, other)
			}
		}
	}
	fmt.Println(best)
}
