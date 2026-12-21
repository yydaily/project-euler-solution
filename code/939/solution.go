package main

import (
	"fmt"
)

func smallerOf(x, y int) int {
	if x < y {
		return x
	}
	return y
}

func solve(n int) int64 {
	const mod int64 = 1234567891
	part := make([][]int32, n+1)
	for i := range part {
		part[i] = make([]int32, n/2+1)
	}
	part[0][0] = 1
	lower, prev := make([]int64, n+1), make([]int64, n+1)
	for i := range prev {
		prev[i] = 1
	}
	var answer int64
	for a := 1; a < n; a++ {
		for j := 1; j <= smallerOf(a, n-a); j++ {
			x := int64(part[a][j-1])
			part[a][j] = int32((x + int64(part[a-j][smallerOf(a-j, j)])) % mod)
		}
		var same [2]int64
		var smaller int64
		for b := 0; b < n-a; b++ {
			smaller = (smaller + lower[b]) % mod
			same[b%2] = (same[b%2] + prev[b]) % mod
			t := n - b
			ways := (smaller + same[t%2]) % mod
			answer = (answer + int64(part[a][smallerOf(a, t-a)])*ways) % mod
			lower[b] = (lower[b] + prev[b]) % mod
			prev[b] = 0
			if b > a {
				prev[b] = int64(part[a][smallerOf(a, b-a)])
			}
		}
	}
	return answer
}

func main() {
	fmt.Println(solve(5000))
}
