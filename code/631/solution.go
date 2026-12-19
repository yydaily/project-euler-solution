package main

import (
	"fmt"
)

func solve(n int64, m int) int64 {
	const mod = 1000000007
	inf := m + 1
	type state struct {
		left               int64
		budget, a, b, need int
	}
	memo := make(map[state]int64)
	var count func(int64, int, int, int, int) int64
	count = func(left int64, budget, a, b, need int) int64 {
		if left < int64(need) {
			return 0
		}
		if b == 0 {
			return (left - int64(need) + 1) % mod
		}
		key := state{left, budget, a, b, need}
		if value, ok := memo[key]; ok {
			return value
		}
		var total int64
		if need == 0 {
			total++
		}
		for i := 0; i <= min(b, budget) && int64(i) < left; i++ {
			upper := i
			if i < a {
				upper = b
				if b != inf {
					upper--
				}
			}
			total += count(left-1, budget-i, min(a, i), upper, max(i, need-1))
		}
		memo[key] = total % mod
		return memo[key]
	}
	return count(n, m, inf, inf, 0)
}
func main() { fmt.Println(solve(1e18, 40)) }
