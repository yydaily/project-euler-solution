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
	fact, inv := make([]int32, end), make([]int32, end)
	fact[0] = 1
	for i := 1; i < end; i++ {
		fact[i] = int32(int64(fact[i-1]) * int64(i) % mod)
	}
	inv[end-1] = int32(power(int64(fact[end-1]), mod-2))
	for i := end - 1; i > 0; i-- {
		inv[i-1] = int32(int64(inv[i]) * int64(i) % mod)
	}
	var total int64
	for offset, marked := range sieve(start+1, end-start-1) {
		if marked {
			continue
		}
		p := start + 1 + offset
		total++
		for j := 1; j*j <= p; j++ {
			i := p - ceilRoot(int64(p)*int64(j)*int64(j))
			total += int64(fact[i+j]) * int64(inv[i]) % mod * int64(inv[j]) % mod
		}
	}
	return total % mod
}
func main() { fmt.Println(solve(10000000, 10010000)) }
