package main

import (
	"fmt"
)

const mod, inv6 int64 = 1000000007, 166666668

func failures(capacity, n int64) int64 {
	half := capacity / 2
	if n <= half || capacity <= 2 {
		return 0
	}
	extra := n - half
	var m int64
	if extra > half/2 {
		m = (extra - half/2) % mod
	}
	center := m * (m - 1) % mod * (4*m + 1) % mod * inv6 % mod
	return (3*failures(half, extra) + center) % mod
}

func triples(n int64) int64 {
	n %= mod
	return (n + 1) * (n + 2) % mod * (n + 3) % mod * inv6 % mod
}

func solve(n int64) int64 {
	total, k := int64(0), int64(1)
	for half := int64(1); half < n; half *= 2 {
		end := 2 * half
		if end > n {
			end = n
		}
		count := (triples(end) - triples(half) + mod) % mod
		total = (total + k*count + failures(2*half, end)) % mod
		k++
	}
	return total
}

func main() {
	fmt.Println(solve(1111111111111111111))
}
