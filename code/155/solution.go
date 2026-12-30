package main

import "fmt"

type fraction struct{ p, q int }

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	const limit = 18
	layers := make([][]fraction, limit+1)
	layers[1] = []fraction{{1, 1}}
	// Both components are at most Fibonacci(limit + 1).
	prev, bound := 0, 1
	for n := 1; n <= limit; n++ {
		prev, bound = bound, prev+bound
	}
	seen := make([][]bool, bound+1)
	for q := 1; q <= bound; q++ {
		seen[q] = make([]bool, q+1)
	}
	seen[1][1] = true
	pairs := 1
	for n := 2; n <= limit; n++ {
		for i := 1; i <= n/2; i++ {
			for _, x := range layers[i] {
				for _, y := range layers[n-i] {
					p, q := x.p*y.q+x.q*y.p, x.q*y.q
					factor := gcd(p, q)
					p, q = p/factor, q/factor
					if p > q {
						p, q = q, p
					}
					if seen[q][p] {
						continue
					}
					seen[q][p] = true
					pairs++
					if n < limit {
						layers[n] = append(layers[n], fraction{p, q}, fraction{q, p})
					}
				}
			}
		}
	}
	// Only unit capacitance is its own reciprocal.
	fmt.Println(2*pairs - 1)
}
