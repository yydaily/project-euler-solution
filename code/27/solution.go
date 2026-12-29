package main

import "fmt"

const limit = 1000
const bound = 3*limit + 2 // Upper bound for f(2).

var composite [bound + 1]bool

func init() {
	for p := 2; p*p <= bound; p++ {
		if !composite[p] {
			for m := p * p; m <= bound; m += p {
				composite[m] = true
			}
		}
	}
}

func isPrime(value int) bool {
	if value < 2 {
		return false
	}
	if value <= bound {
		return !composite[value]
	}
	if value%2 == 0 {
		return false
	}
	for d := 3; d*d <= value; d += 2 {
		if value%d == 0 {
			return false
		}
	}
	return true
}

func main() {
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
