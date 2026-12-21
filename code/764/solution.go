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
func fourth(x int64) int64 { return x * x * x * x }
func solve(n int64) int64 {
	var total int64
	for a := int64(1); fourth(a) <= n; a += 2 {
		u := fourth(a)
		for b := a + 2; u+fourth(b) <= 2*n; b += 2 {
			if gcd(a, b) != 1 {
				continue
			}
			v := fourth(b)
			total = (total + (v-u)/8 + a*b + (u+v)/2) % 1000000000
		}
		for b := int64(1); 4*(u+4*fourth(b)) <= n; b++ {
			if gcd(a, b) != 1 {
				continue
			}
			v := 4 * fourth(b)
			x := u - v
			if x < 0 {
				x = -x
			}
			total = (total + x + 4*a*b + 4*(u+v)) % 1000000000
		}
	}
	return total
}
func main() { fmt.Println(solve(10000000000000000)) }
