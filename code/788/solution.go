package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod int64 = 1000000007
	inv := make([]int64, n/2+1)
	var count, total int64
	tie := int64(1)
	for length := 1; length <= n; length++ {
		if length%2 == 1 {
			count = (10*count + tie) % mod
		} else {
			m := int64(length / 2)
			inv[m] = 1
			if m > 1 {
				inv[m] = mod - mod/m*inv[mod%m]%mod
			}
			half := tie * (9 * (2*m - 1)) % mod * inv[m] % mod
			tie = 2 * half % mod
			count = (10*count + mod - half) % mod
		}
		total = (total + 9*count) % mod
	}
	return total
}
func main() { fmt.Println(solve(2022)) }
