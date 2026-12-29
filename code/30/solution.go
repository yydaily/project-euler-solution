package main

import "fmt"

func main() {
	var fifthPowers [10]int
	for d := range fifthPowers {
		fifthPowers[d] = d * d * d * d * d
	}

	// Split n into two blocks of at most three decimal digits.
	const base = 1000
	var powerSum [base]int
	for i := 1; i < base; i++ {
		powerSum[i] = powerSum[i/10] + fifthPowers[i%10]
	}

	limit := 6 * fifthPowers[9]
	highParts := make(map[int][]int)
	for a := 0; a <= limit/base; a++ {
		key := base*a - powerSum[a]
		highParts[key] = append(highParts[key], a)
	}

	total := 0
	for b := 0; b < base; b++ {
		for _, a := range highParts[powerSum[b]-b] {
			n := base*a + b
			if n >= 10 {
				total += n
			}
		}
	}
	fmt.Println(total)
}
