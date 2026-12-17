package main

import "fmt"

func primeFactors(n int) []int {
	var factors []int
	for p := 2; p*p <= n; p++ {
		if n%p == 0 {
			factors = append(factors, p)
			for n%p == 0 {
				n /= p
			}
		}
	}
	if n > 1 {
		factors = append(factors, n)
	}
	return factors
}

func powerOfTen(exponent int, modulus int64) int64 {
	result, base := int64(1), int64(10)
	for exponent > 0 {
		if exponent%2 != 0 {
			result = result * base % modulus
		}
		base = base * base % modulus
		exponent /= 2
	}
	return result
}

func repunitLength(n int) int {
	// The order of 10 modulo 9n divides phi(9n).
	modulus := 9 * n
	order := modulus
	for _, p := range primeFactors(modulus) {
		order -= order / p
	}
	for _, p := range primeFactors(order) {
		for order%p == 0 && powerOfTen(order/p, int64(modulus)) == 1 {
			order /= p
		}
	}
	return order
}

func main() {
	const threshold = 1_000_000
	for n := threshold + 1; ; n += 2 {
		if n%5 != 0 && repunitLength(n) > threshold {
			fmt.Println(n)
			break
		}
	}
}
