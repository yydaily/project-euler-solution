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
func solve(n int64) int64 {
	var total int64
	for y := int64(1); y*y*y*y <= n; y++ {
		for x := int64(1); x <= y; x++ {
			square := (x + y) * (x + y)
			b := y * y * square
			if b > n {
				break
			}
			if gcd(x, y) != 1 {
				continue
			}
			a, c, k := x*x*square, x*x*y*y, n/b
			total += (a + b + c) * (k * (k + 1) / 2)
		}
	}
	return total
}
func main() { fmt.Println(solve(1000000000)) }
