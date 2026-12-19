package main

import (
	"fmt"
)

func power(x int64, e int, limit int64) int64 {
	result := int64(1)
	for i := 0; i < e; i++ {
		if result > limit/x {
			return limit + 1
		}
		result *= x
	}
	return result
}
func root(n int64, e int) int64 {
	lo, hi := int64(1), n+1
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if power(mid, e, n) <= n {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}
func solve(n int64) int64 {
	var total int64
	for e := 2; power(2, e, n) <= n; e++ {
		a := root(n, e)
		// For bases below a all possible return points fit.
		weight := int64(1)
		for x := a - 1; x >= 2; x = root(x, e) {
			total += (x - 1) * weight
			weight += 2
		}
		slack := n - power(a, e, n)
		var levels, valid int64
		for {
			levels++
			if a <= slack {
				valid++
			}
			r := root(a, e)
			if power(r, e, a) != a {
				break
			}
			a = r
		}
		total += levels * valid
	}
	return total
}
func main() { fmt.Println(solve(1e18)) }
