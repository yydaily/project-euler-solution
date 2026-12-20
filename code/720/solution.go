package main

import (
	"fmt"
)

const mod int64 = 1000000007

// Emit all but the two endpoints. A local value x adds a*x+b to its digit.
func interior(n, a, b, left, rank int64) int64 {
	if n == 4 {
		rank = (rank*left + 1 + 2*a + b) % mod
		return (rank*(left-1) + a + b) % mod
	}
	m := n / 2
	rank = interior(m, 2*a+1, b, left, rank)
	left -= m - 2
	rank = (rank*left + a + b) % mod
	rank = (rank*(left-1) + m - 2 + a*(n-2) + b) % mod
	return interior(m, 2*a, a+b, left-2, rank)
}
func solve(n int64) int64 { return (interior(n, 0, 0, n-1, 0) + 1) % mod }
func main()               { fmt.Println(solve(1 << 25)) }
