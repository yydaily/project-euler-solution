package main

import "fmt"

func main() {
	// Nine distinct primes are necessary, and replacing 23 by 29 already fails.
	base, phi := int64(1), int64(1)
	for _, p := range []int64{2, 3, 5, 7, 11, 13, 17, 19, 23} {
		base *= p
		phi *= p - 1
	}
	// For d = base * m with no new primes, m * gap must exceed 15499.
	gap := 15499*base - 94744*phi
	multiplier := 15499/gap + 1
	fmt.Println(base * multiplier)
}
