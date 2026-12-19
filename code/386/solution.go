package main

import "fmt"

var primes []int
var pi = make(map[int]int)

func sieve(n int) {
	// All later arguments are floor quotients of n, in decreasing order.
	var values []int
	for i := 1; i <= n; i = n/(n/i) + 1 {
		values = append(values, n/i)
		pi[n/i] = n/i - 1
	}
	for p := 2; p*p <= n; p++ {
		if pi[p] == pi[p-1] {
			continue
		}
		primes = append(primes, p)
		for _, x := range values {
			if x < p*p {
				break
			}
			pi[x] -= pi[x/p] - pi[p-1]
		}
	}
}

func visit(bound, first int, poly []int) int64 {
	// Count every single remaining prime of exponent one in one step.
	half := len(poly) / 2
	width := poly[half]
	if half > 0 {
		width += poly[half-1]
	}
	total := int64(pi[bound]-first) * int64(width)
	for i := first; i < len(primes); i++ {
		p := primes[i]
		if p*p > bound {
			break
		}
		rest := bound / p
		for e := 1; rest > 0; e++ {
			// Multiply by 1 + x + ... + x^e with a sliding window.
			next := make([]int, len(poly)+e)
			window := 0
			for j := range next {
				if j < len(poly) {
					window += poly[j]
				}
				if j > e {
					window -= poly[j-e-1]
				}
				next[j] = window
			}
			if e > 1 {
				total += int64(next[len(next)/2])
			}
			if rest > p {
				total += visit(rest, i+1, next)
			}
			rest /= p
		}
	}
	return total
}

func main() {
	const n = 100_000_000
	sieve(n)
	fmt.Println(1 + visit(n, 0, []int{1}))
}
