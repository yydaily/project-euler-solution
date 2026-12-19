package main

import (
	"fmt"
)

const mod int64 = 987654321

func solve(n int64) int64 {
	survivor, total, bit := int64(1), int64(1), int64(1)
	for bit <= n/2 {
		bit *= 2
	}
	for bit > 1 {
		m := n / bit % mod
		bit /= 2
		// First include both 2m and 2m+1, then adjust the even prefix.
		survivor = 2 * (m + 1 - survivor + mod) % mod
		total = (1 + 2*m*(m+3) - 4*total + 4*mod) % mod
		if n&bit == 0 {
			total = (total - survivor + mod) % mod
		}
	}
	return total
}
func main() { fmt.Println(solve(1000000000000000000)) }
