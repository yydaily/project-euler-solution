package main

import "fmt"

var memo = make(map[int64]int64)

func countFractions(limit int64) int64 {
	if count, ok := memo[limit]; ok {
		return count
	}
	total := limit * (limit - 1) / 2
	// Subtract pairs with gcd >= 2, grouping equal quotients.
	for first := int64(2); first <= limit; {
		quotient := limit / first
		last := limit / quotient
		total -= (last - first + 1) * countFractions(quotient)
		first = last + 1
	}
	memo[limit] = total
	return total
}

func main() {
	fmt.Println(countFractions(1000000))
}
