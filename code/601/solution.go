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

func solve() int64 {
	var multiple, total int64 = 1, 0
	for s := int64(1); s <= 31; s++ {
		upper := (int64(1) << (2 * s)) - 2
		next := multiple / gcd(multiple, s+1) * (s + 1)
		total += upper/multiple - upper/next
		multiple = next
	}
	return total
}
func main() { fmt.Println(solve()) }
