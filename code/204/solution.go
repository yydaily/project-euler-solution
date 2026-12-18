package main

import (
	"fmt"
	"math/bits"
)

var primes = [...]int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41,
	43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97}

func count(i, limit int) int {
	if limit <= primes[i] {
		return limit
	}
	if i == 0 {
		return bits.Len(uint(limit))
	}
	// Split according to divisibility by the largest allowed prime.
	return count(i-1, limit) + count(i, limit/primes[i])
}

func main() {
	fmt.Println(count(len(primes)-1, 1_000_000_000))
}
