package main

import (
	"fmt"
)

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
func solve(n int64) int64 {
	var total int64
	for u := int64(1); 3*u*u*u*u <= n; u++ {
		first := 1 - u%2
		bad := make([]bool, u)
		t := u
		for t%2 == 0 {
			t /= 2
		}
		for p := int64(3); t > 1; p += 2 {
			if p*p > t {
				p = t
			}
			if t%p != 0 {
				continue
			}
			for v := first * p; v < u; v += 2 * p {
				bad[v] = true
			}
			for t%p == 0 {
				t /= p
			}
		}
		for v := first; v < u; v += 2 {
			c := u*u + v*v
			if 3*c*c > n {
				break
			}
			if bad[v] {
				continue
			}
			real, imag := u*u-v*v, 2*u*v
			for sign := int64(1); sign >= -1; sign -= 2 {
				if v == 0 && sign < 0 {
					continue
				}
				x := abs(2*real - sign*3*imag)
				y := abs(2*imag + sign*3*real)
				if x%13 == 0 && y%13 == 0 {
					continue
				}
				a, b := min(x, y), max(x, y)
				if b*max(a, c) <= n {
					total = (total + (a+b)*c + a*b) % 1000000000
				}
			}
		}
	}
	return total
}
func main() { fmt.Printf("%09d\n", solve(10_000_000_000_000_000)) }
