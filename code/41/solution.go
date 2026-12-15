package main

import "fmt"

func isPrime(n int) bool {
	if n < 2 || n%2 == 0 {
		return n == 2
	}
	for d := 3; d*d <= n; d += 2 {
		if n%d == 0 {
			return false
		}
	}
	return true
}

func largestPrime(prefix int, digits string) int {
	if len(digits) == 0 {
		if isPrime(prefix) {
			return prefix
		}
		return 0
	}

	// Removing one digit preserves descending order for the remaining choices.
	for i := 0; i < len(digits); i++ {
		next := prefix*10 + int(digits[i]-'0')
		if prime := largestPrime(next, digits[:i]+digits[i+1:]); prime != 0 {
			return prime
		}
	}
	return 0
}

func main() {
	// For 2 <= k <= 9, only k = 7 and 4 have digit sums not divisible by 3.
	for _, digits := range []string{"7654321", "4321"} {
		if prime := largestPrime(0, digits); prime != 0 {
			fmt.Println(prime)
			return
		}
	}
}
