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

var memo = map[key][]int64{}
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

// Each cache entry contains the answers for lengths 1 through length.
func row(length, top, left, right int, stable bool) []int64 {
	state := key{length, top, left, right, stable}
	if result, ok := memo[state]; ok {
		return result
	}
	result := make([]int64, length+1)
	if left == 0 || right == 0 {
		return result
	}
	if top == 0 {
		if left == anyMask && right == anyMask {
			result[1] = 1
		}
	} else if stable {
		for pair := 0; pair < 4; pair++ {
			a, b := reduceMask(left, pair>>1), reduceMask(right, pair&1)
			child := row(length, top/2, a, b, false)
			for k := 1; k <= length; k++ {
				result[k] = (result[k] + patterns[k][pair]*child[k]) % mod
			}
		}
	} else if top%2 == 0 {
		base := row(length, top-1, left, right, false)
		u := row(length, top-1, left, top, false)
		v := result
		if left != top {
			v = row(length, top, top, right, false)
		}
		first, last := accepts(left, top), accepts(right, top)
		for k := 1; k <= length; k++ {
			total := base[k]
			for i := 0; i < k; i++ {
				j := k - 1 - i
				x, y := u[i], v[j]
				if i == 0 {
					x = first
				}
				if j == 0 {
					y = last
				}
				total = (total + x*y) % mod
			}
			result[k] = total
		}
	} else {
		base := row(length, top, left, right, true)
		u := row(length, top, left, 1, true)
		v := result
		if left != 1 {
			v = row(length, top, 1, right, false)
		}
		for k := 1; k <= length; k++ {
			total := base[k]
			for i := 1; i < k; i++ {
				total = (total + u[i]*v[k-i]) % mod
			}
			result[k] = total
		}
	}
	memo[state] = result
	return result
}
func dp(length, top, left, right int, stable bool) int64 {
	return row(length, top, left, right, stable)[length]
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
