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

func isLeftTruncatable(n int) bool {
	for power := 10; power < n; power *= 10 {
		if !isPrime(n % power) {
			return false
		}
	}
	return true
}

func sumExtensions(prefix int) int {
	total := 0
	// Every prefix is prime, so removing digits from the right always works.
	for _, digit := range [...]int{1, 3, 7, 9} {
		n := prefix*10 + digit
		if !isPrime(n) {
			continue
		}
		if isLeftTruncatable(n) {
			total += n
		}
		// A failed left truncation can still lead to a solution, e.g. 31 -> 313.
		total += sumExtensions(n)
	}
	return total
}

func main() {
	total := 0
	for _, prime := range [...]int{2, 3, 5, 7} {
		total += sumExtensions(prime)
	}
	fmt.Println(total)
}
