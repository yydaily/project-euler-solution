package main

import (
	"fmt"
)

func solve(limit int64) int64 {
	const mod = 999999937
	total, c, bit := int64(0), int64(1), int64(1)
	for a := int64(1); a <= limit; a++ {
		if c*c < a {
			c++
		}
		exponent := a * a
		for 2*bit <= exponent {
			bit *= 2
		}
		x, y := c, int64(1)
		for mask := bit / 2; mask > 0; mask >>= 1 {
			x, y = (x*x+(a*y%mod)*y)%mod, 2*x*y%mod
			if exponent&mask != 0 {
				x, y = (c*x+a*y)%mod, (x+c*y)%mod
			}
		}
		total += 2 * x
		if c*c != a {
			total--
		}
	}
	return total % mod
}
func main() { fmt.Println(solve(5_000_000)) }
