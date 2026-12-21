package main

import (
	"fmt"
)

const mod = 1020340567

func solve(n int) int32 {
	sums := make([]int32, n+1)
	power := int32(1)
	for i := 1; i <= n; i++ {
		sums[i] = power
		power = power * 2 % mod
	}
	sums[1] = 2
	var total int32
	for d := 1; d <= n; d++ {
		total = (total + sums[d]) % mod
		for j := 2 * d; j <= n; j += d {
			sums[j] -= sums[d]
			if sums[j] < 0 {
				sums[j] += mod
			}
		}
	}
	return total
}

func main() {
	fmt.Println(solve(10000000))
}
