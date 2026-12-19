package main

import (
	"fmt"
)

func solve(n int64) int64 {
	const mod = 1000000007
	products := map[int64]bool{1: true}
	var row [11]int64
	for i := 0; i <= 10; i++ {
		full, odd := int64(len(products)), int64(0)
		for x := range products {
			odd += x % 2
		}
		for j := 0; j <= 10-i; j++ {
			for k := 0; k <= 10-i-j; k++ {
				row[i+j+k] += (full + int64(j)*odd) * int64((j+1)*(k+1)*(k+2)*(k+3)/6)
			}
		}
		if i == 10 {
			break
		}
		next := make(map[int64]bool)
		for y := int64(1); y <= 30; y++ {
			rest := y
			for _, p := range []int64{2, 3, 5, 7} {
				for rest%p == 0 {
					rest /= p
				}
			}
			if rest == 1 {
				for x := range products {
					next[x*y] = true
				}
			}
		}
		products = next
	}
	// Newton expansion in binomial coefficients.
	var inv [11]int64
	inv[1] = 1
	total, choose := row[0], int64(1)
	for k := int64(1); k <= 10; k++ {
		if k > 1 {
			inv[k] = mod - mod/k*inv[mod%k]%mod
		}
		choose = choose * (n - k + 1) % mod * inv[k] % mod
		for j := int64(0); j <= 10-k; j++ {
			row[j] = row[j+1] - row[j]
		}
		total = (total + row[0]*choose) % mod
	}
	return (total + mod) % mod
}
func main() { fmt.Println(solve(10001)) }
