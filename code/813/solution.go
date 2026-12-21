package main

import (
	"fmt"
)

const mod int64 = 1000000007

func solve(exponent, shifts int) int64 {
	coeff := make([]byte, 3*exponent+1)
	coeff[0] = 1
	degree := 0
	for step := 1; step <= exponent; step *= 2 {
		if exponent&step == 0 {
			continue
		}
		for i := degree; i >= 0; i-- {
			coeff[i+step] ^= coeff[i]
			coeff[i+3*step] ^= coeff[i]
		}
		degree += 3 * step
	}
	base := int64(2)
	for i := 0; i < shifts; i++ {
		base = base * base % mod
	}
	var value int64
	for i := degree; i >= 0; i-- {
		value = (value*base + int64(coeff[i])) % mod
	}
	return value
}

func main() {
	fmt.Println(solve(6561, 52))
}
