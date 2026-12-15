package main

import "fmt"

func isPrime(value int) bool {
	if value < 2 {
		return false
	}
	if value%2 == 0 {
		return value == 2
	}
	for d := 3; d*d <= value; d += 2 {
		if value%d == 0 {
			return false
		}
	}
	return true
}

func main() {
	const limit = 1000
	// The first two values are b and 1 + a + b, both at most 2 * limit.
	var primes []int
	for value := 2; value <= 2*limit; value++ {
		if isPrime(value) {
			primes = append(primes, value)
		}
	}

	longest, product := 0, 0
	for _, b := range primes {
		if b > limit {
			break
		}
		for _, second := range primes {
			a := second - b - 1
			if a >= limit {
				break
			}

			n := 2 // Both f(0) and f(1) are prime.
			for isPrime(n*n + a*n + b) {
				n++
			}
			if n > longest {
				longest, product = n, a*b
			}
		}
	}
	fmt.Println(product)
}
