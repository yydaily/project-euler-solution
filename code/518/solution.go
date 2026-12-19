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
	for k := 2; k <= n/4; k++ {
		if k%2 != 0 && k != 3 {
			continue
		}
		step := 1
		if k == 3 {
			step = 2
		}
		for u := 1; k*(u+1)*(u+1) <= n; u++ {
			if k == 3 && u > 1 {
				break
			}
			a := k*u*u - 1
			if a != 2 && composite[a/2] {
				continue
			}
			for v := u + 1; k*v*v <= n; v += step {
				b, c := k*u*v-1, k*v*v-1
				if !composite[b/2] && !composite[c/2] && gcd(u, v) == 1 {
					total += int64(a + b + c)
				}
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(100000000)) }
