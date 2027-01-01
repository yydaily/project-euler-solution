package main

import (
	"fmt"
)

const mod = 998244353

func solve(n int) int32 {
	var answer int64
	for _, start := range []int{0, 1, 3} {
		dp := make([][4]int64, n+3)
		dp[2][start] = 1
		for col := 0; col < 2*n; col++ {
			// Row k represents k-2 pairs, with two zero rows for padding.
			for k := n + 2; k >= 2; k-- {
				a, b, c, d := dp[k][0], dp[k][1], dp[k][2], dp[k][3]
				x, y, z, w := dp[k-1][0], dp[k-1][1], dp[k-1][2], dp[k-1][3]
				sum := a + b + c + d
				dp[k][0] = (3*a + b + c + x + 3*(y+z+w) + dp[k-2][3]) % mod
				dp[k][1] = (sum + a + b + z + w) % mod
				dp[k][2] = (sum + a + c + y + w) % mod
				dp[k][3] = sum % mod
			}
		}
		if start == 1 {
			answer += 2 * dp[n+2][2]
		} else {
			answer += dp[n+2][start]
		}
	}
	return int32(answer % mod)
}

func main() {
	fmt.Println(solve(1000))
}
