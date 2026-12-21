package main

import (
	"fmt"
)

const mod = 998244353

func solve(n int) int32 {
	var answer int32
	for start := 0; start < 4; start++ {
		dp, next := make([][4]int32, n+1), make([][4]int32, n+1)
		dp[0][start] = 1
		for col := 0; col < 2*n; col++ {
			for i := range next {
				next[i] = [4]int32{}
			}
			for mask := 0; mask < 4; mask++ {
				for left := 0; left < 4; left++ {
					for right := 0; right < 4; right++ {
						if left&right != 0 {
							continue
						}
						match := mask & left
						gain := (match & 1) + (match >> 1)
						if left|right == 0 {
							gain++
						}
						for k := gain; k <= n; k++ {
							sum := next[k][right] + dp[k-gain][mask]
							if sum >= mod {
								sum -= mod
							}
							next[k][right] = sum
						}
					}
				}
			}
			dp, next = next, dp
		}
		end := (start >> 1) | ((start & 1) << 1)
		answer = (answer + dp[n][end]) % mod
	}
	return answer
}

func main() {
	fmt.Println(solve(1000))
}
