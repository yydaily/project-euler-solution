package main

import (
	"fmt"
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
	total := fact[m]
	for a := 1; a <= m; a++ {
		u := a * (a - 1) / 2
		for b := 1; b <= m; b++ {
			v, g := b*(b-1)/2, gcd(a, b)
			wins := make([]int, g)
			for i := 0; i < a; i++ {
				for j := 0; j < b; j++ {
					if pos[u+i] > pos[v+j] {
						wins[(i+b-j)%g]++
					}
				}
			}
			var subtotal int64
			for i := 0; i < a; i++ {
				count := 0
				for j := 0; j < b; j++ {
					if pos[u+i] < pos[v+j] {
						count += wins[(i+b-j)%g]
					}
				}
				subtotal += fact[n-1-pos[u+i]] * int64(count)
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
