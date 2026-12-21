package main

import (
	"fmt"
	"sort"
)

func solve(n int64) int64 {
	fib := []int64{1, 2}
	for fib[len(fib)-1] <= n {
		k := len(fib)
		fib = append(fib, fib[k-1]+fib[k-2])
	}
	memo := map[int64]int64{0: 1}
	var count func(int64) int64
	count = func(x int64) int64 {
		if x < 0 {
			return 0
		}
		if v, ok := memo[x]; ok {
			return v
		}
		i := sort.Search(len(fib), func(i int) bool { return fib[i] > x }) - 1
		memo[x] = (1 << i) + count(x-fib[i]) - count(fib[i+1]-3-x)
		return memo[x]
	}
	return count(n)
}
func main() { fmt.Println(solve(10000000000000)) }
