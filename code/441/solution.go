package main

import "fmt"

func main() {
	const n, limit = 10000000, 5000000
	// 2 marks numbers with no prime factor processed yet.
	mu := make([]int8, limit+1)
	mu[1] = 1
	for i := 2; i <= limit; i++ {
		mu[i] = 2
	}
	for p := 2; p <= limit; p++ {
		if mu[p] != 2 {
			continue
		}
		for i := p; i <= limit; i += p {
			if mu[i] == 2 {
				mu[i] = -1
			} else {
				mu[i] = -mu[i]
			}
		}
		if p <= limit/p {
			for i := p * p; i <= limit; i += p * p {
				mu[i] = 0
			}
		}
	}

	// Adding pairs with larger coordinate j increases A by H(j-1)/j.
	last := 0
	var h, a, sum float64
	for d := limit; d > 0; d-- {
		if mu[d] == 0 {
			continue
		}
		t := n / d
		for last < t {
			last++
			u := 1 / float64(last)
			a += h * u
			h += u
		}
		sum += float64(mu[d]) * a / float64(d) / float64(d)
	}
	fmt.Printf("%.4f\n", n/2.0-1+sum)
}
