package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod = 1000000007
	inner := make([]int64, n+1)
	for depth := (n - 1) / 5; depth >= 0; depth-- {
		row := make([]int64, n+1)
		row[1] = int64(depth)
		for size := 4; size <= n-5*depth; size++ {
			var ways int64
			if size >= 6 {
				ways = inner[size-5]
			}
			s := size - 2
			for left := 1; 2*left <= s; left++ {
				term := row[left] * row[s-left]
				ways += term
				if 2*left != s {
					ways += term
				}
				// Four doubled products fit in int64.
				if left%4 == 0 {
					ways %= mod
				}
			}
			row[size] = ways % mod
		}
		inner = row
	}
	var total int64
	for _, v := range inner {
		total += v
	}
	return total % mod
}
func main() { fmt.Println(solve(2000)) }
