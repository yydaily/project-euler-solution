package main

import "fmt"

const mod int64 = 100000007

func power(x int64, e int) int64 {
	r := int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			r = r * x % mod
		}
		x = x * x % mod
	}
	return r
}

func solve(n int) int64 {
	m := (n + 1) / 2
	fact, inv := make([]int64, m+1), make([]int64, m+1)
	fact[0] = 1
	for i := 1; i <= m; i++ {
		fact[i] = fact[i-1] * int64(i) % mod
	}
	inv[m] = power(fact[m], int(mod-2))
	for i := m; i > 0; i-- {
		inv[i-1] = inv[i] * int64(i) % mod
	}

	var total int64
	for edges := 0; edges <= 2; edges++ {
		// d double gaps, a occupied seats after phase one: n = 2a - 1 + d + edges.
		start := (n + 4 - edges) / 3
		choices := power(2, n+1-edges-2*start)
		if edges == 1 {
			choices *= 2
		}
		for a := start; 2*a <= n+1-edges; a++ {
			d := n + 1 - edges - 2*a
			layouts := fact[a-1] * inv[d] % mod * inv[a-1-d] % mod
			orders := fact[a] * fact[d+edges] % mod * fact[a-1] % mod
			total += layouts * orders % mod * choices % mod
			choices = choices * ((mod + 1) / 4) % mod // d decreases by two.
		}
	}
	return total % mod
}

func main() { fmt.Println(solve(1000000)) }
