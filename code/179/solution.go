package main

import "fmt"

func main() {
	const limit = 10000000
	divisors := make([]uint16, limit+1)
	exponent := make([]uint8, limit+1)
	var primes []int
	total := 0
	divisors[1] = 1
	for n := 2; n <= limit; n++ {
		if divisors[n] == 0 {
			if n <= limit/n {
				primes = append(primes, n)
			}
			divisors[n] = 2
			exponent[n] = 1
		}
		if divisors[n] == divisors[n-1] {
			total++
		}
		for _, p := range primes {
			if p > limit/n {
				break
			}
			product := n * p
			if n%p == 0 {
				// Increase the exponent of the smallest prime factor.
				e := uint16(exponent[n])
				exponent[product] = exponent[n] + 1
				divisors[product] = divisors[n] / (e + 1) * (e + 2)
				break
			}
			exponent[product] = 1
			divisors[product] = divisors[n] * 2
		}
	}
	fmt.Println(total)
}
