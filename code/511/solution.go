package main

import (
	"fmt"
)

const mod int64 = 1000000000

func multiply(a, b []int64) []int64 {
	k := len(a)
	raw := make([]int64, 2*k)
	// In each batch a cell receives at most eight products.
	for i, v := range a {
		if v != 0 {
			for j, u := range b {
				raw[i+j] += u * v
			}
		}
		if i%8 == 7 || i == k-1 {
			for j := range raw {
				raw[j] %= mod
			}
		}
	}
	for i := 0; i < k; i++ {
		raw[i] = (raw[i] + raw[i+k]) % mod
	}
	return raw[:k]
}
func solve(n, k int64) int64 {
	base, result := make([]int64, k), make([]int64, k)
	for d := int64(1); d*d <= n; d++ {
		if n%d != 0 {
			continue
		}
		base[d%k]++
		if d*d != n {
			base[n/d%k]++
		}
	}
	result[0] = 1
	for e := n; e > 0; e >>= 1 {
		if e&1 != 0 {
			result = multiply(result, base)
		}
		if e > 1 {
			base = multiply(base, base)
		}
	}
	return result[(k-n%k)%k]
}
func main() { fmt.Printf("%09d\n", solve(1234567898765, 4321)) }
