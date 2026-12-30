package main

import (
	"fmt"
	"math"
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

const mod = 1000000007

func power(base, e int64) int64 {
	result := int64(1)
	for ; e > 0; e >>= 1 {
		if e&1 != 0 {
			result = result * base % mod
		}
		base = base * base % mod
	}
	return result
}
func ceilRoot(x int64) int {
	y := int64(math.Sqrt(float64(x)))
	if y*y < x {
		y++
	}
	return int(y)
}
func solve(start, end int) int64 {
	fact := make([]int32, end)
	fact[0] = 1
	for i := 1; i < end; i++ {
		fact[i] = int32(int64(fact[i-1]) * int64(i) % mod)
	}

	// Accumulate each binomial as a fraction and invert the denominator only once.
	var num, den int64 = 0, 1
	for offset, marked := range sieve(start+1, end-start-1) {
		if marked {
			continue
		}
		p := start + 1 + offset
		num = (num + den) % mod
		for j := 1; j*j <= p; j++ {
			i := p - ceilRoot(int64(p)*int64(j)*int64(j))
			divisor := int64(fact[i]) * int64(fact[j]) % mod
			num = (num*divisor + den*int64(fact[i+j])) % mod
			den = den * divisor % mod
		}
	}
	return num * power(den, mod-2) % mod
}
func main() { fmt.Println(solve(10000000, 10010000)) }
