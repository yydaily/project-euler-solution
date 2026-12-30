package main

import (
	"fmt"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func solve(n int) int64 {
	if n < 2 {
		return 0
	}
	composite := make([]bool, n/2)
	composite[0] = true
	for d := 3; d*d < n; d += 2 {
		if !composite[d/2] {
			for i := d * d / 2; i < n/2; i += d {
				composite[i] = true
			}
		}
	}
	var total int64
	// The only odd k uses u = 1 and even v.
	for v := 2; 3*v*v <= n; v += 2 {
		b, c := 3*v-1, 3*v*v-1
		if !composite[b/2] && !composite[c/2] {
			total += int64(2 + b + c)
		}
	}
	var candidates []int
	for k := 2; k <= n/4; k += 2 {
		candidates = candidates[:0]
		for v := 1; k*v*v <= n; v++ {
			c := k*v*v - 1
			if composite[c/2] {
				continue
			}
			// Earlier candidates already have a prime first term.
			for _, u := range candidates {
				b := k*u*v - 1
				if !composite[b/2] && gcd(u, v) == 1 {
					total += int64(k*u*u - 1 + b + c)
				}
			}
			candidates = append(candidates, v)
		}
	}
	return total
}
func main() { fmt.Println(solve(100000000)) }
