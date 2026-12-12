package main

import "fmt"

func sumPrimesBelow(limit int) int64 {
	if limit <= 2 {
		return 0
	}

	// Index i represents the odd number 2*i + 1.
	composite := make([]bool, limit/2)
	for p := 3; p <= (limit-1)/p; p += 2 {
		if composite[p/2] {
			continue
		}
		for multiple := p * p; multiple < limit; multiple += 2 * p {
			composite[multiple/2] = true
		}
	}

	sum := int64(2) // The only even prime.
	for p := 3; p < limit; p += 2 {
		if !composite[p/2] {
			sum += int64(p)
		}
	}
	return sum
}

func main() {
	fmt.Println(sumPrimesBelow(2000000))
}
