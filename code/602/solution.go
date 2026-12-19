package main

import (
	"fmt"
)

const mod = 1000000007

func coefficient(n, k int64) int64 {
	inverse := make([]int64, k+1)
	inverse[1] = 1
	var choose, total int64 = 1, 0
	for j := int64(0); j < k; j++ {
		base, power := k-j, int64(1)
		for e := n; e > 0; e >>= 1 {
			if e&1 != 0 {
				power = power * base % mod
			}
			base = base * base % mod
		}
		total = (total + choose*power) % mod
		i := j + 1
		if i > 1 {
			inverse[i] = mod - (mod/i)*inverse[mod%i]%mod
		}
		choose = (mod - choose) * (n + 1 - j) % mod * inverse[i] % mod
	}
	return total
}
func main() { fmt.Println(coefficient(10000000, 4000000)) }
