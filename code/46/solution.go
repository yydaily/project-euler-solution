package main

import "fmt"

func isOddPrime(n int) bool {
	for d := 3; d*d <= n; d += 2 {
		if n%d == 0 {
			return false
		}
	}
	return true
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
