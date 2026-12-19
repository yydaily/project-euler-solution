package main

import (
	"fmt"
)

func solve(n int64) int64 {
	const limit = 2200000
	phi := make([]int64, limit+1)
	for i := range phi {
		phi[i] = int64(i)
	}
	for p := 2; p <= limit; p++ {
		if phi[p] == int64(p) {
			for j := p; j <= limit; j += p {
				phi[j] -= phi[j] / int64(p)
			}
		}
	}
	budget, points := 2*n, int64(1)
	for s := int64(2); s <= limit; s++ {
		cost := s * phi[s]
		if cost > budget {
			extra := budget / s
			if extra%2 == 1 && s%2 == 0 && budget%s < 2 {
				panic("balance not certified")
			}
			return points + extra
		}
		points += phi[s]
		budget -= cost
	}
	panic("increase sieve limit")
}
func main() { fmt.Println(solve(1000000000000000000)) }
