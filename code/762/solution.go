package main

import (
	"fmt"
)

func digit(s, i int) int { return (s >> (2 * (i % 4))) & 3 }
func solve(n int) int64 {
	var cost [256]int
	var edges [256][]int
	var dp [4][256]int64
	for s := range cost {
		for i := 0; i < 4; i++ {
			cost[s] += digit(s, i)
		}
	}
	for s := 1; s < 256; s++ {
		if cost[s] >= 4 {
			continue
		}
		for t := range cost {
			if cost[t] >= 4 {
				continue
			}
			i := 0
			for ; i < 4; i++ {
				left := digit(s, i) + digit(s, i+3) - digit(t, i)
				if left < 0 || left > 1 {
					break
				}
			}
			if i == 4 {
				edges[s] = append(edges[s], t)
			}
		}
	}
	for step := 0; step < n; step++ {
		for s, out := range edges {
			if len(out) == 0 {
				continue
			}
			var total int64
			for _, t := range out {
				if t == 0 {
					if step == 0 {
						total++
					}
				} else if step >= cost[t] {
					total += dp[(step-cost[t])%4][t]
				}
			}
			dp[step%4][s] = total % 1000000000
		}
	}
	return dp[(n-1)%4][1]
}
func main() { fmt.Println(solve(100000)) }
