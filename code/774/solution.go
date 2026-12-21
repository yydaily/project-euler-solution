package main

import (
	"fmt"
)

const mod int64 = 998244353
const anyMask = -1

type key struct {
	length, top, left, right int
	stable                   bool
}

var memo = map[key]int64{}
var patterns [124][4]int64

func reduceMask(v, bit int) int {
	if v == anyMask || v&bit != 0 {
		return anyMask
	}
	return v >> 1
}
func accepts(v, x int) int64 {
	if v == anyMask || v&x != 0 {
		return 1
	}
	return 0
}
func dp(length, top, left, right int, stable bool) int64 {
	if left == 0 || right == 0 {
		return 0
	}
	if top == 0 {
		if length == 1 && left == anyMask && right == anyMask {
			return 1
		}
		return 0
	}
	state := key{length, top, left, right, stable}
	if v, ok := memo[state]; ok {
		return v
	}
	var total int64
	if stable {
		for pair, ways := range patterns[length] {
			a, b := reduceMask(left, pair>>1), reduceMask(right, pair&1)
			total = (total + ways*dp(length, top/2, a, b, false)) % mod
		}
	} else if top%2 == 0 {
		total = dp(length, top-1, left, right, false)
		for i := 0; i < length; i++ {
			j := length - 1 - i
			a, b := accepts(left, top), accepts(right, top)
			if i > 0 {
				a = dp(i, top-1, left, top, false)
			}
			if j > 0 {
				b = dp(j, top, top, right, false)
			}
			total = (total + a*b) % mod
		}
	} else {
		total = dp(length, top, left, right, true)
		for i := 1; i < length; i++ {
			total = (total + dp(i, top, left, 1, true)*dp(length-i, top, 1, right, false)) % mod
		}
	}
	memo[state] = total
	return total
}
func solve(n, bound int) int64 {
	patterns[1] = [4]int64{1, 0, 0, 1}
	for i := 2; i <= n; i++ {
		for j := 0; j <= 2; j += 2 {
			patterns[i][j] = (patterns[i-1][j] + patterns[i-1][j+1]) % mod
			patterns[i][j+1] = patterns[i-1][j]
		}
	}
	return dp(n, bound, anyMask, anyMask, false)
}
func main() { fmt.Println(solve(123, 123456789)) }
