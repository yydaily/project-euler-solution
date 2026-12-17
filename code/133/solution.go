package main

import "fmt"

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

func main() {
	const limit = 100_000
	composite := make([]bool, limit)
	for p := 2; p*p < limit; p++ {
		if !composite[p] {
			for n := p * p; n < limit; n += p {
				composite[n] = true
			}
		}
	}

	total := 2 + 3 + 5 // These primes never divide R(10^n).
	for p := 7; p < limit; p++ {
		if composite[p] {
			continue
		}
		// Keep only the powers of 2 and 5 in p - 1.
		rest := p - 1
		for rest%2 == 0 {
			rest /= 2
		}
		for rest%5 == 0 {
			rest /= 5
		}
		exponent := (p - 1) / rest
		if powerOfTen(exponent, int64(p)) != 1 {
			total += p
		}
	}
	fmt.Println(total)
}
