package main

import (
	"fmt"
)

func sieve(start, length int) []bool {
	composite := make([]bool, length)
	for d := 2; d*d < start+length; d++ {
		first := max(d*d, (start+d-1)/d*d)
		for i := first - start; i < length; i += d {
			composite[i] = true
		}
	}
	return composite
}

func inverse(x, p int64) int64 {
	a, b, y := int64(1), int64(0), p
	for y != 0 {
		a, b = b, a-(x/y)*b
		x, y = y, x%y
	}
	return (a + p) % p
}
func solve(start, length, k int) int64 {
	var total int64
	for i, marked := range sieve(start, length) {
		if !marked {
			total += inverse(int64(k-1), int64(start+i))
		}
	}
	return total
}
func main() { fmt.Println(solve(1000000000, 100000, 100000)) }
