package main

import (
	"fmt"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func solve(limit int64) int64 {
	var total int64
	for s := int64(-1); s <= 1; s += 2 {
		for q := int64(1); q*q <= 8*limit; q++ {
			start := q/4 + 1
			if s == 1 {
				start = -(q - 1) / 4
			}
			factor, step := int64(1), (4+s)*q
			if q%2 == 0 {
				factor = 2
			}
			for _, divisor := range []int64{1, 3, 5, 15} {
				if gcd(q, divisor) != 1 {
					continue
				}
				g := factor * divisor
				last := g*limit/step - q
				// 4 is its own inverse modulo every divisor of 15.
				first := start + ((-4*s*q-start)%divisor+divisor)%divisor
				if factor == 2 && first%2 == 0 {
					first += divisor
				}
				for p := first; p <= last && 2*(p+q)*(p+q) <= (4-s)*q*q; p += g {
					if gcd(4*p+s*q, 15) != divisor || gcd(p, q) != 1 {
						continue
					}
					per := step * (q + p) / g
					k := limit / per
					total += per * k * (k + 1) / 2
				}
			}
		}
	}
	return total
}

func main() {
	fmt.Println(solve(10000000))
}
