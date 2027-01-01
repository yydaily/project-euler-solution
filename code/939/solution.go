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
	width := n / 3
	history := make([]int32, width*(width+1)/2)
	full, part := make([]int64, n/2+1), make([]int64, n/2+1)
	full[0] = 1
	lower, prev := make([]int64, n+1), make([]int64, n+1)
	for i := range prev {
		prev[i] = 1
	}
	var answer int64
	for a := 1; a < n; a++ {
		for j := 1; j <= smallerOf(a, n-a); j++ {
			// Column j reads the entry from j rows ago before replacing it.
			slot := j*(j-1)/2 + a%j
			var older int64
			if a < 2*j {
				older = full[a-j]
			} else {
				older = int64(history[slot])
			}
			part[j] = (part[j-1] + older) % mod
			if a+2*j <= n {
				history[slot] = int32(part[j])
			}
		}
		if 2*a <= n {
			full[a] = part[a]
		}
		var same [2]int64
		var smaller int64
		for b := 0; b < n-a; b++ {
			smaller = (smaller + lower[b]) % mod
			same[b%2] = (same[b%2] + prev[b]) % mod
			t := n - b
			ways := (smaller + same[t%2]) % mod
			answer = (answer + part[smallerOf(a, t-a)]*ways) % mod
			lower[b] = (lower[b] + prev[b]) % mod
			prev[b] = 0
			if b > a {
				prev[b] = part[smallerOf(a, b-a)]
			}
		}
	}
	return answer
}

func main() {
	fmt.Println(solve(5000))
}
