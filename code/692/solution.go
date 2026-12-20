package main

import (
	"fmt"
)

func solve(n int64) int64 {
	fib, sums := []int64{1, 2}, []int64{1, 3}
	i := 1
	for fib[i]+fib[i-1] <= n {
		sums = append(sums, sums[i]+sums[i-1]+fib[i])
		fib = append(fib, fib[i]+fib[i-1])
		i++
	}
	var ans int64
	for ; i >= 0; i-- {
		if fib[i] <= n {
			n -= fib[i]
			ans += sums[i]
		}
	}
	return ans
}
func main() { fmt.Println(solve(23416728348467685)) }
