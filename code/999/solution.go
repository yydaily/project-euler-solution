package main

import (
	"fmt"
)

const mod int64 = 1234567891

var memo = map[int64]int64{0: 0, 1: 1, 2: 1, 3: 1, 4: 2}

func cube(x int64) int64 { return x * x % mod * x % mod }

func solve(n int64) int64 {
	if v, ok := memo[n]; ok {
		return v
	}
	k := n / 2
	a, b, c := solve(k-2), solve(k-1), solve(k)
	d, e := solve(k+1), solve(k+2)
	var value int64
	if n%2 == 1 {
		left, right := e*cube(c)%mod, b*cube(d)%mod
		if k%2 == 1 {
			value = left - 2*right
		} else {
			value = right - 2*left
		}
	} else {
		diff := e*b%mod*b%mod - a*d%mod*d%mod
		value = c * diff
		if k%2 == 1 {
			value = -value
		}
	}
	memo[n] = (value%mod + mod) % mod
	return memo[n]
}

func main() {
	fmt.Println(solve(1000000000000000003))
}
