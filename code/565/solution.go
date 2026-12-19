package main

import (
	"fmt"
	"math"
)

func multiples(n, t int64) int64 { m := n / t; return t * (m * (m + 1) / 2) }
func exact(n, t, p int64) int64 {
	value := multiples(n, t)
	if t <= n/p {
		value -= multiples(n, t*p)
	}
	return value
}
func inverse(p int64) int64 {
	u, v, x, y := int64(4034), p, int64(1), int64(0)
	for v != 0 {
		x, y = y, x-u/v*y
		u, v = v, u%v
	}
	return (x + p) % p
}

type event struct{ t, p int64 }

func solve(n int64) int64 {
	root, size := int64(math.Sqrt(float64(n))), (n+1)/4034
	composite, bad := make([]bool, root+1), make([]bool, size+1)
	var total int64
	var small []event
	for p := int64(2); p <= root; p++ {
		if composite[p] {
			continue
		}
		for i := p * p; i <= root; i += p {
			composite[i] = true
		}
		if 4034%p != 0 {
			j := (p*p + 4034) / 4034
			j += (inverse(p) - j%p + p) % p
			for ; j <= size; j += p {
				bad[j] = true
			}
		}
		t, sigma := p, p+1
		for t <= n/p {
			t *= p
			sigma = (sigma + t) % 2017
			if sigma == 0 {
				total += exact(n, t, p)
				if t <= n/12101 {
					small = append(small, event{t, p})
				}
			}
		}
	}
	for j := int64(1); j <= size; j++ {
		if bad[j] {
			continue
		}
		p := 4034*j - 1
		total += exact(n, p, p)
		if p <= n/12101 {
			small = append(small, event{p, p})
		}
	}
	// No three qualifying prime powers can fit.
	for i, a := range small {
		for _, b := range small[:i] {
			t := a.t * b.t
			if a.p == b.p || t > n {
				continue
			}
			total -= exact(n, t, a.p)
			if t <= n/b.p {
				total += exact(n, t*b.p, a.p)
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(100000000000)) }
