package main

import "fmt"

func winning(n int) int64 {
	if n <= 1 {
		return 0
	}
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
	// The lowest bit on which target and Grundy value differ never changes.
	if g[n] == 1 {
		return 0
	}
	diff := g[n] ^ 1
	bit := diff & -diff
	stride := 2 * bit
	size /= stride
	current := make([]int64, size)
	below := make([]int64, size)
	next := make([]int64, size)
	current[0] = 1
	var total int64
	for k := n; k >= 2; k-- {
		// Only a zero remainder allows a root cut and borrows on subtraction.
		skip := 0
		if g[k]%stride == bit {
			skip = 1
			total = (total + current[0]) % mod
		}
		left, right := g[k-1]/stride, g[k-2]/stride
		for i := skip; i < size; i++ {
			if current[i] == 0 {
				continue
			}
			a, b := (i-skip)^right, (i-skip)^left
			below[a] = (below[a] + current[i]) % mod
			next[b] = current[i]
		}
		current, below, next = below, next, current
		clear(next)
	}
	if g[1]%stride == bit {
		total = (total + current[0]) % mod
	}
	return total
}

func main() { fmt.Println(winning(10000)) }
