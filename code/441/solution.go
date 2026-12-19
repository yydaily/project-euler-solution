package main

import "fmt"

func main() {
	const n, limit = 10000000, 5000000
	mu := make([]int32, limit+1)
	mu[1] = 1
	for i := 1; i <= limit; i++ {
		if mu[i] != 0 {
			for j := i + i; j <= limit; j += i {
				mu[j] -= mu[i]
			}
		}
	}
	last, half := 0, 0
	var h, h2, a, a2, sum float64
	for d := limit; d > 0; d-- {
		if mu[d] == 0 {
			continue
		}
		t := n / d
		for last < t {
			last++
			u := 1 / float64(last)
			h += u
			h2 += u * u
		}
		for half < t/2 {
			half++
			u := 1 / float64(half)
			a += u
			a2 += u * u
		}
		term := (h*h-h2+n*a2)/2 - float64(d)*a
		sum += float64(mu[d]) * term / float64(d) / float64(d)
	}
	fmt.Printf("%.4f\n", sum)
}
