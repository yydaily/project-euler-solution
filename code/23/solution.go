package main

import (
	"fmt"
	"math/big"
)

func main() {
	const limit = 28123
	divisorSums := make([]int, limit+1)
	for d := 1; 2*d <= limit; d++ {
		for multiple := 2 * d; multiple <= limit; multiple += d {
			divisorSums[multiple] += d
		}
	}

	var abundant, shifted, canBeSum big.Int
	for n := 1; n <= limit; n++ {
		if divisorSums[n] > n {
			abundant.SetBit(&abundant, n, 1)
		}
	}

	// At least one term of a valid pair is at most limit / 2.
	for a := 1; 2*a <= limit; a++ {
		if abundant.Bit(a) != 0 {
			shifted.Lsh(&abundant, uint(a))
			canBeSum.Or(&canBeSum, &shifted)
		}
	}

	total := 0
	for n := 1; n <= limit; n++ {
		if canBeSum.Bit(n) == 0 {
			total += n
		}
	}
	fmt.Println(total)
}
