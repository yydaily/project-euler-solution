package main

import (
	"fmt"
)

const mod = 1000000000

func solve(n int) int64 {
	composite := make([]bool, n+1)
	weights := map[int64]int64{2: 1}
	singles := 0
	for p := 2; p <= n; p++ {
		if composite[p] {
			continue
		}
		if p > n/p {
			singles++
			continue
		}
		for j := p * p; j <= n; j += p {
			composite[j] = true
		}
		e := 1
		for power := p; power <= n/p; power *= p {
			e++
		}
		next := make(map[int64]int64)
		for v, w := range weights {
			reduced := int64(1)
			for j := 0; j < e; j++ {
				reduced = reduced * v % mod
			}
			full := reduced * v % mod
			next[full] = (next[full] + w) % mod
			next[reduced] = (next[reduced] - w + mod) % mod
		}
		weights = next
	}
	coeff := make([]int64, singles+1)
	coeff[0] = 1
	for i := 1; i <= singles; i++ {
		for j := i; j > 0; j-- {
			coeff[j] = (coeff[j-1] - coeff[j] + mod) % mod
		}
		coeff[0] = mod - coeff[0]
	}
	var total int64
	for v, w := range weights {
		var subtotal int64
		for _, c := range coeff {
			subtotal = (subtotal + c*v) % mod
			v = v * v % mod
		}
		total = (total + w*subtotal) % mod
	}
	return total
}
func main() { fmt.Println(solve(50000)) }
