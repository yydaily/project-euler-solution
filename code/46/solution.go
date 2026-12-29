package main

import "fmt"

// Only odd numbers >= 3 are queried. Index i represents 2*i + 1.
var composite []bool

func isOddPrime(n int) bool {
	if n/2 >= len(composite) {
		composite = make([]bool, n) // Sieve odd numbers below 2*n.
		for p := 3; p*p < 2*n; p += 2 {
			if composite[p/2] {
				continue
			}
			for i := p * p / 2; i < n; i += p {
				composite[i] = true
			}
		}
	}
	return !composite[n/2]
}

func isCounterexample(n int) bool {
	// k = 0 rules out primes. All remainders are odd and at least 3.
	for k := 0; 2*k*k <= n-3; k++ {
		if isOddPrime(n - 2*k*k) {
			return false
		}
	}
	return true
}

func main() {
	for n := 9; ; n += 2 {
		if isCounterexample(n) {
			fmt.Println(n)
			return
		}
	}
}
