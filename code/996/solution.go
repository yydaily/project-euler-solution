package main

import (
	"fmt"
)

const MOD int64 = 1234567891

func inverse(x int64) int64 {
	if x == 1 {
		return 1
	}
	return MOD - MOD/x*inverse(MOD%x)%MOD
}

func solve(n, days int) int64 {
	var run [124][124]int64
	var dp [124][124]int64
	var poly [125]int64
	poly[0] = 1
	for k := 1; k <= n; k++ {
		// poly contains the coefficients of (2+y)^(k-1).
		for i := k; i <= n; i++ {
			run[i][k] = poly[i-k]
			if i > k {
				run[i][k] += poly[i-k-1]
			}
			run[i][k] %= MOD
		}
		run[k][k] = (run[k][k] - int64(k) + MOD) % MOD
		for j := k; j > 0; j-- {
			poly[j] = (2*poly[j] + poly[j-1]) % MOD
		}
		poly[0] = 2 * poly[0] % MOD
	}

	dp[0][0] = 1
	for i := 1; i <= n; i++ {
		for k := 0; k <= i; k++ {
			dp[i][k] = dp[i-1][k]
		}
		for len := 2; len <= i; len++ {
			before := max(0, i-len-1)
			for k := (len + 1) / 2; k <= len; k++ {
				for j := 0; j <= before; j++ {
					dp[i][k+j] = (dp[i][k+j] + run[len][k]*dp[before][j]) % MOD
				}
			}
		}
	}
	var answer int64
	var choose int64 = 1
	for k := 0; k <= n; k++ {
		answer = (answer + dp[n][k]*choose) % MOD
		choose = choose * int64(days/2-k) % MOD * inverse(int64(k+1)) % MOD
	}
	return answer
}

func main() {
	fmt.Println(solve(123, 4567891))
}
