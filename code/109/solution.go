package main

import "fmt"

func main() {
	const limit = 100
	// Zero represents an unused slot. Equal scores on different beds stay distinct.
	scores := []int{0, 25, 50}
	var finishes [limit]int
	finishes[50] = 1
	for i := 1; i <= 20; i++ {
		scores = append(scores, i, 2*i, 3*i)
		finishes[2*i] = 1
	}
	for i := 1; i < limit; i++ {
		finishes[i] += finishes[i-1]
	}

	total := 0
	for i, a := range scores {
		for _, b := range scores[i:] {
			if remaining := limit - 1 - a - b; remaining >= 0 {
				total += finishes[remaining]
			}
		}
	}
	fmt.Println(total)
}
