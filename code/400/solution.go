package main

import "fmt"

func winning(n int) int64 {
	const mod = 1_000_000_000_000_000_000
	g := make([]int, n+1)
	g[1] = 1
	size := 2
	for k := 2; k <= n; k++ {
		g[k] = 1 + (g[k-1] ^ g[k-2])
		for size <= g[k] {
			size *= 2
		}
	}
	current := make([]int64, size)
	below := make([]int64, size)
	next := make([]int64, size)
	current[1] = 1
	var total int64
	for k := n; k >= 2; k-- {
		total = (total + current[0]) % mod
		for t := 1; t < size; t++ {
			if current[t] == 0 {
				continue
			}
			a, b := (t-1)^g[k-2], (t-1)^g[k-1]
			below[a] = (below[a] + current[t]) % mod
			next[b] = current[t]
		}
		current, below, next = below, next, current
		clear(next)
	}
	return (total + current[0]) % mod
}

func main() { fmt.Println(winning(10000)) }
