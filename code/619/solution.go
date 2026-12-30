package main

import (
	"fmt"
	"math"
)

type row map[int]bool

func (r row) toggle(p int) {
	if r[p] {
		delete(r, p)
	} else {
		r[p] = true
	}
}
func solve(a, b int) int {
	factor := make([]int, b+1)
	rank := 0
	covered := true
	for p := 2; p <= b; p++ {
		if factor[p] != 0 {
			continue
		}
		for j := p; j <= b; j += p {
			factor[j] = p
		}
		lo, hi := (a-1)/p, b/p
		if hi <= lo {
			continue
		}
		rank++
		if p <= hi {
			t := int(math.Sqrt(float64(hi)))
			if t*t <= lo {
				covered = false
			}
		}
	}

	// Small primes have singleton rows. Each larger prime adds its own pivot.
	if covered {
		ways, base := int64(1), int64(2)
		for e := b - a + 1 - rank; e > 0; e /= 2 {
			if e%2 == 1 {
				ways = ways * base % 1000000007
			}
			base = base * base % 1000000007
		}
		return int(ways - 1)
	}

	basis := make(map[int]row)
	ways := 1
	for i := a; i <= b; i++ {
		r := make(row)
		for x := i; x > 1; x /= factor[x] {
			r.toggle(factor[x])
		}
		for len(r) > 0 {
			p := 0
			for q := range r {
				p = max(p, q)
			}
			if basis[p] == nil {
				basis[p] = r
				break
			}
			for q := range basis[p] {
				r.toggle(q)
			}
		}
		if len(r) == 0 {
			ways = ways * 2 % 1000000007
		}
	}
	return ways - 1
}
func main() { fmt.Println(solve(1000000, 1234567)) }
