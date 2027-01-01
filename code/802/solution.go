package main

import (
	"fmt"
	"math"
)

const mod = 1020340567

func solve(n int) int32 {
	r := int(math.Sqrt(float64(n)))
	size := r + n/(r+1)
	sums := make([]int32, size+1)
	// Visit the distinct floor quotients of n in increasing order.
	for i := 1; i <= size; i++ {
		t := i
		if i > r {
			t = n / (size + 1 - i)
		}
		total, base := int64(1), int64(2)
		for e := t; e > 0; e /= 2 {
			if e%2 == 1 {
				total = total * base % mod
			}
			base = base * base % mod
		}
		for left := 2; left <= t; {
			q := t / left
			right := t / q
			index := q
			if q > r {
				index = size + 1 - n/q
			}
			total -= int64(right-left+1) * int64(sums[index])
			left = right + 1
		}
		sums[i] = int32((total%mod + mod) % mod)
	}
	return sums[size]
}

func main() {
	fmt.Println(solve(10000000))
}
