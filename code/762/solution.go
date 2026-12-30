package main

import (
	"fmt"
)

const mod int64 = 1_000_000_000

// Extract powers of the requested parity from f(x)*g(-x).
func parityProduct(f, g []int64, bit int) []int64 {
	out := make([]int64, len(f))
	for i, a := range f {
		for j := bit ^ (i & 1); j < len(g); j += 2 {
			term := a * g[j]
			if j&1 != 0 {
				term = -term
			}
			out[(i+j)/2] += term
		}
	}
	for i := range out {
		out[i] %= mod
	}
	return out
}
func solve(n int) int64 {
	// Generating function for the states reachable from (1, 0, 0, 0).
	p := []int64{1, 0, -2, -2, -1, 3, 0, 2}
	q := []int64{1, -2, -2, 1, 3, 5, -4, 2, -4}
	for n--; n > 0; n /= 2 {
		p = parityProduct(p, q, n&1)
		q = parityProduct(q, q, 0)
	}
	return (p[0] + mod) % mod
}
func main() { fmt.Println(solve(100000)) }
