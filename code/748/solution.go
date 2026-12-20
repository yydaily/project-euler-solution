package main

import (
	"fmt"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
func solve(n int64) int64 {
	var total int64
	for u := int64(1); 2*u*u*u*u <= n; u++ {
		for v := 1 - u%2; v < u; v += 2 {
			c := u*u + v*v
			if 2*c*c > n {
				break
			}
			if gcd(u, v) != 1 {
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
