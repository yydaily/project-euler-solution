package main

import (
	"fmt"
	"sort"
)

const mod int64 = 100000000

var fib = []int64{1, 2}
var memo = make(map[int64]int64)

func triangle(m int64) int64 {
	m %= 2 * mod // Keep the factor of two until after division.
	return m * (m + 1) / 2 % mod
}

func prefix(n int64) int64 {
	if n < 3 {
		return 0
	}
	if v, ok := memo[n]; ok {
		return v
	}
	j := sort.Search(len(fib), func(i int) bool { return fib[i] > n })
	f := fib[j-1]
	t, h := n-f, (f-1)/2
	// M(f+i) = i for 2*i < f, otherwise M(i).
	total := prefix(f - 1)
	if t <= h {
		total += triangle(t)
	} else {
		total += triangle(h) + prefix(t) - prefix(h)
	}
	memo[n] = (total + mod) % mod
	return memo[n]
}

func main() {
	const limit = 1_000_000_000_000_000_000
	for fib[len(fib)-1] <= limit {
		n := len(fib)
		fib = append(fib, fib[n-1]+fib[n-2])
	}
	fmt.Println(prefix(limit))
}
