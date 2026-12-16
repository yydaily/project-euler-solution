package main

import (
	"fmt"
	"math/big"
	"slices"
)

func isCandidate(firstSum int) bool {
	value := big.NewInt(int64(firstSum))
	var reversed big.Int
	// The first addition has already happened. Check sums 1 through 50.
	for step := 1; step <= 50; step++ {
		digits := value.String()
		rev := []byte(digits)
		slices.Reverse(rev)
		if digits == string(rev) {
			return false
		}
		if step < 50 {
			reversed.SetString(string(rev), 10)
			value.Add(value, &reversed)
		}
	}
	return true
}

func main() {
	const limit = 10_000
	// Equal first sums have identical remaining steps. Count every starting number.
	var frequency [2 * limit]int
	for n := 1; n < limit; n++ {
		reversed := 0
		for x := n; x > 0; x /= 10 {
			reversed = reversed*10 + x%10
		}
		frequency[n+reversed]++
	}

	count := 0
	for sum, times := range frequency {
		if times > 0 && isCandidate(sum) {
			count += times
		}
	}
	fmt.Println(count)
}
