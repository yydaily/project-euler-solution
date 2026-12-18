package main

import "fmt"

var primes = [...]int64{
	2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41,
	43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97,
}

func count(start int, k, quotient int64) int64 {
	// Inclusion-exclusion weight (-1)^k * C(k-1, 3).
	var total int64
	if k >= 4 {
		total = (k - 1) * (k - 2) * (k - 3) / 6 * quotient
		if k%2 == 1 {
			total = -total
		}
	}
	for i := start; i < len(primes) && primes[i] <= quotient; i++ {
		total += count(i+1, k+1, quotient/primes[i])
	}
	return total
}

func main() { fmt.Println(count(0, 0, 10000000000000000-1)) }
