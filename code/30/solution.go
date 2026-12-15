package main

import "fmt"

func main() {
	var fifthPowers [10]int
	for d := range fifthPowers {
		fifthPowers[d] = d * d * d * d * d
	}

	// Seven digits can contribute at most 7 * 9^5, less than 1,000,000.
	limit := 6 * fifthPowers[9]
	total := 0
	for n := 10; n <= limit; n++ {
		sum := 0
		for digits := n; digits > 0; digits /= 10 {
			sum += fifthPowers[digits%10]
		}
		if sum == n {
			total += n
		}
	}
	fmt.Println(total)
}
