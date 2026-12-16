package main

import "fmt"

// All candidates are odd and at least 3.
func isOddPrime(n int64, primes []int64) bool {
	for _, p := range primes {
		if p*p > n {
			break
		}
		if n%p == 0 {
			return false
		}
	}
	return true
}

func main() {
	var primes []int64
	var primeCount int64
	for side := int64(3); ; side += 2 {
		// Each non-square corner is below side^2, so earlier odd primes suffice.
		square := side * side
		for k := int64(1); k <= 3; k++ {
			if isOddPrime(square-k*(side-1), primes) {
				primeCount++
			}
		}
		if 10*primeCount < 2*side-1 {
			fmt.Println(side)
			return
		}

		// Extend the divisor list for the next layer.
		if isOddPrime(side, primes) {
			primes = append(primes, side)
		}
	}
}
