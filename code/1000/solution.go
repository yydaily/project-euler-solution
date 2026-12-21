package main

import (
	"fmt"
	"slices"
)

const mod int64 = 1000000007

func maxAnd(n int) int64 {
	var total int64
	for bit := 1; bit <= n; bit *= 2 {
		count := 0
		for i := 1; i <= n; i++ {
			if i&bit != 0 {
				count++
			}
		}
		total += int64(bit) * int64(count/2) * int64((count+1)/2)
	}
	return total
}

func maxXor(n int) int64 {
	// For n <= 1000 each endpoint fits in ten bits.
	edges := make([]int64, 0, n*(n-1)/2)
	for i := 1; i <= n; i++ {
		for j := 1; j < i; j++ {
			w := int64(i*i ^ j*j)
			edges = append(edges, w<<20|int64(i<<10|j))
		}
	}
	slices.Sort(edges)
	best := make([]int64, n+1)
	var answer int64
	for _, edge := range edges {
		w := edge >> 20
		i, j := (edge>>10)&1023, edge&1023
		a, b := best[i], best[j]
		best[i], best[j] = max(a, b+w), max(b, a+w)
		answer = max(answer, max(a, b)+w)
	}
	return answer
}

func unreachable(n int) int64 {
	var total int64
	for bit := 1; bit < n; bit *= 2 {
		size := n/(2*bit) + 1
		count := make([]int64, size)
		for i := 0; i < n; i++ {
			if i&bit != 0 {
				count[i/(2*bit)]++
			}
		}
		for x, a := range count {
			for y, b := range count {
				if x^y < size {
					total += a * b * count[x^y]
				}
			}
		}
	}
	return total
}

func solve(n int) int64 {
	a, b, c := maxAnd(n), maxXor(n), unreachable(n)
	for i := 3; i <= n; i++ {
		a, b, c = b, c, a*b%mod*c%mod
	}
	return c
}

func main() {
	fmt.Println(solve(1000))
}
