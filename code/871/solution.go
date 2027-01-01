package main

import (
	"fmt"
)

func drifting(n int) int {
	next, degree := make([]int, n), make([]int, n)
	used := make([]bool, n)
	for x := range next {
		v := int64(x)
		next[x] = int((v*v*v + v + 1) % int64(n))
		degree[next[x]]++
	}
	count := 0
	for start := range degree {
		for x := start; degree[x] == 0; x = next[x] {
			degree[x] = -1
			y := next[x]
			if !used[x] && !used[y] {
				used[y] = true
				count++
			}
			degree[y]--
		}
	}
	// Start at an occupied vertex if the cycle has one.
	for pass := 0; pass < 2; pass++ {
		for x, d := range degree {
			if d <= 0 || (pass == 0 && !used[x]) {
				continue
			}
			pending := false
			for y := x; degree[y] > 0; y = next[y] {
				degree[y] = 0
				if !used[y] && pending {
					count++
				}
				pending = !used[y] && !pending
			}
		}
	}
	return count
}

func solve() int {
	sum := 0
	for n := 100001; n <= 100100; n++ {
		sum += drifting(n)
	}
	return sum
}

func main() {
	fmt.Println(solve())
}
