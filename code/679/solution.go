package main

import (
	"fmt"
	"strings"
)

func solve(n int) int64 {
	if n < 4 {
		return 0
	}
	var hit [256]int
	for i, word := range []string{"FREE", "FARE", "AREA", "REEF"} {
		code := 0
		for _, c := range word {
			code = 4*code + strings.IndexRune("AEFR", c)
		}
		hit[code] = 1 << i
	}
	var dp [64][16]int64
	for i := range dp {
		dp[i][0] = 1
	}
	for length := 3; length < n; length++ {
		var next [64][16]int64
		for code, bit := range hit {
			for mask, count := range dp[code/4] {
				if mask&bit == 0 {
					next[code%64][mask|bit] += count
				}
			}
		}
		dp = next
	}
	var ans int64
	for _, row := range dp {
		ans += row[15]
	}
	return ans
}
func main() { fmt.Println(solve(30)) }
