package main

import (
	"fmt"
)

func solve(n int64) int64 {
	limit := min(int64(2200000), 2*n+2)
	phi := make([]int64, limit+1)
	for i := range phi {
		phi[i] = int64(i)
	}
	for p := int64(2); p <= limit; p++ {
		if phi[p] == p {
			for j := p; j <= limit; j += p {
				phi[j] -= phi[j] / p
			}
		}
	}
	budget, points := 2*n, int64(1)
	for s := int64(2); s <= limit; s++ {
		cost := s * phi[s]
		if cost > budget {
			extra := budget / s
			// An odd number of steps with no slack needs an exact balance.
			// At sums 18 and 30 no three distinct paired offsets sum to zero.
			if extra%2 == 1 && s%2 == 0 && budget%s == 0 {
				if s%4 == 0 || extra == 1 || extra == phi[s]-1 || s == 18 || s == 30 {
					extra--
				}
			}
			return points + extra
		}
		points += phi[s]
		budget -= cost
	}
	panic("increase sieve limit")
}
func main() { fmt.Println(solve(1000000000000000000)) }
