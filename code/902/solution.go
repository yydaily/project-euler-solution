package main

import (
	"fmt"
	"sort"
)

const mod int64 = 1000000007

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func solve(m int) int64 {
	n := m * (m + 1) / 2
	pos := make([]int, n)
	fact, inv := make([]int64, n+1), make([]int64, n+1)
	fact[0], inv[1] = 1, 1
	for i := 1; i <= n; i++ {
		x := int64(i)
		pos[mod*x%int64(n)] = i - 1
		fact[i] = fact[i-1] * x % mod
		if i > 1 {
			inv[i] = mod - mod/x*inv[mod%x]%mod
		}
	}
	order := make([][]int, m+1)
	for a := 1; a <= m; a++ {
		u := a * (a - 1) / 2
		order[a] = make([]int, a)
		for i := range order[a] {
			order[a][i] = i
		}
		sort.Slice(order[a], func(i, j int) bool {
			return pos[u+order[a][i]] < pos[u+order[a][j]]
		})
	}
	total := fact[m]
	for a := 1; a <= m; a++ {
		u := a * (a - 1) / 2
		for b := 1; b <= m; b++ {
			v, g := b*(b-1)/2, gcd(a, b)
			seen, wins := make([]int, g), make([]int, g)
			weights := make([]int64, g)
			j := 0
			for _, i := range order[a] {
				x := pos[u+i]
				// Count strictly smaller labels in each right index class.
				for j < b && pos[v+order[b][j]] < x {
					seen[order[b][j]%g]++
					j++
				}
				for r, less := range seen {
					d := (i + g - r) % g
					if a == b && d == 0 {
						continue
					}
					wins[d] += less
					weights[d] += int64(b/g-less) * fact[n-1-x]
				}
			}
			var subtotal int64
			for d, count := range wins {
				subtotal += int64(count) * weights[d]
			}
			times := fact[m] * int64(g) % mod * inv[a] % mod * inv[b] % mod
			total = (total + subtotal%mod*times) % mod
		}
	}
	return total
}

func main() {
	fmt.Println(solve(100))
}
