package main

import "fmt"

const limit = 4000000

// 3^15 exceeds twice the required number of solutions.
var primes = []int64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47}
var best int64 = 1

func search(index, maxExp int, n, divisors int64) {
	if divisors > 2*limit {
		best = n
		return
	}
	if index == len(primes) {
		return
	}
	p := primes[index]
	// Each additional prime factor costs at least p and at most triples the count.
	budget := (best - 1) / n
	for possible := divisors; possible <= 2*limit; possible *= 3 {
		budget /= p
		if budget == 0 {
			return
		}
	}

	for e := 1; e <= maxExp; e++ {
		if n > (best-1)/p {
			break
		}
		n *= p
		search(index+1, e, n, divisors*int64(2*e+1))
	}
}

func main() {
	for _, p := range primes {
		best *= p
	}
	search(0, 63, 1, 1)
	fmt.Println(best)
}
