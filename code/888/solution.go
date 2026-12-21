package main

import (
	"fmt"
	"math/bits"
)

const mod int64 = 912491249

func inverse(a int64) int64 {
	b, x, y := mod, int64(1), int64(0)
	for b != 0 {
		q := a / b
		a, b = b, a%b
		x, y = y, x-q*y
	}
	if a != 1 {
		panic("noninvertible scale")
	}
	return (x + mod) % mod
}

func solve(n, m int) int64 {
	const start, period = 323, 2 * 79 * 70
	g := make([]int, 2*(start+period))
	var seen [16]int
	for i := 1; i < len(g); i++ {
		for _, d := range []int{1, 2, 4, 9} {
			if i >= d {
				seen[g[i-d]] = i
			}
		}
		for j := 1; j <= i/2; j++ {
			seen[g[j]^g[i-j]] = i
		}
		x := 0
		for x < 16 && seen[x] == i {
			x++
		}
		if x == 16 || (i >= start+period && x != g[i-period]) {
			panic("period check failed")
		}
		g[i] = x
	}
	var count [16]int64
	for i := 1; i <= n && i < start+period; i++ {
		count[g[i]]++
		if i >= start {
			count[g[i]] += int64((n - i) / period)
		}
	}
	var total, scale int64 = 0, 16
	for j := 1; j <= m; j++ {
		scale = scale * int64(j) % mod
	}
	for mask := 0; mask < 16; mask++ {
		var bias int64
		for x, c := range count {
			if bits.OnesCount(uint(mask&x))%2 == 0 {
				bias += c
			} else {
				bias -= c
			}
		}
		var prev, cur int64 = 0, 1
		for j := int64(0); j < int64(m); j++ {
			prev, cur = cur, ((bias+mod)*cur+j*(int64(n)+j-1)%mod*prev)%mod
		}
		total = (total + cur) % mod
	}
	return total * inverse(scale) % mod
}

func main() {
	fmt.Println(solve(12491249, 1249))
}
