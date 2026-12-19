package main

import (
	"fmt"
	"math"
)

const mod int64 = 1000000000

var memo = make(map[int64]int64)

func roots(n int64) int64 {
	r := int64(math.Sqrt(float64(n)))
	return r*(n+1) - r*(r+1)*(2*r+1)/6
}
func copies(n int64) int64 {
	lo, hi := int64(0), int64(1)
	for hi < n && hi+weight(hi) <= n {
		lo, hi = hi, hi*2
	}
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if mid+weight(mid) <= n {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}
func weight(n int64) int64 {
	if n <= 1 {
		return n
	}
	if v, ok := memo[n]; ok {
		return v
	}
	k := copies(n)
	memo[n] = roots(n-k) + weight(k)
	return memo[n]
}
func solve(n int64) int64 {
	var total int64
	for n > 0 {
		k := copies(n)
		circled := (n - k) % (2 * mod)
		total = (total + circled*(circled+1)/2) % mod
		n = k
	}
	return total
}
func main() { fmt.Printf("%09d\n", solve(1000000000000000000)) }
