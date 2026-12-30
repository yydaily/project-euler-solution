package main

import "fmt"

func main() {
	const limit = 10000000
	divisors := make([]uint16, limit+1)
	var primes []int
	total := 0
	divisors[1] = 1
	for n := 2; n <= limit; n++ {
		if divisors[n] == 0 {
			if n <= limit/n {
				primes = append(primes, n)
			}
			divisors[n] = 2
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
				// The counts at n/p, n, n*p form an arithmetic progression.
				divisors[product] = 2*divisors[n] - divisors[n/p]
				break
			}
			divisors[product] = divisors[n] * 2
		}
	}
	fmt.Println(total)
}
