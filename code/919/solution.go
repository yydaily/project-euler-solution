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
			for p := start; 2*(p+q)*(p+q) <= (4-s)*q*q; p++ {
				if gcd(p, q) != 1 {
					continue
				}
				b := 2 * (q*q - p*p)
				c := q * (4*p + s*q)
				a := b + p*(4*p+s*q)
				per := (a + b + c) / gcd(a, gcd(b, c))
				k := limit / per
				total += per * k * (k + 1) / 2
			}
		}
	}
	return total
}

func main() {
	fmt.Println(solve(10000000))
}
