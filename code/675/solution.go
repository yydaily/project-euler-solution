package main

import (
	"fmt"
)

const mod int64 = 1000000087

func solve(n int) int64 {
	num, den := make([]int32, n+1), make([]int32, n+1)
	seen := make([]bool, n+1)
	for i := range num {
		num[i], den[i] = 1, 1
	}
	for p := 2; p <= n; p++ {
		if seen[p] {
			continue
		}
		factor := int64(1)
		for i := p; i <= n; i += p {
			seen[i] = true
			den[i] = int32(int64(den[i]) * factor % mod)
			for j := i; j%p == 0; j /= p {
				factor += 2
			}
			num[i] = int32(int64(num[i]) * factor % mod)
		}
	}
	var product, denominator, total int64 = 1, 1, 0
	for i := 2; i <= n; i++ {
		product = product * int64(num[i]) % mod
		denominator = denominator * int64(den[i]) % mod
		total = (total*int64(den[i]) + product) % mod
	}
	for e := mod - 2; e > 0; e /= 2 {
		if e%2 == 1 {
			total = total * denominator % mod
		}
		denominator = denominator * denominator % mod
	}
	return total
}
func main() { fmt.Println(solve(10000000)) }
