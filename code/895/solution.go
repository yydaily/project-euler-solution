package main

import "fmt"

const mod int64 = 989898989
const inv3, inv6 = (mod + 1) / 3, (mod + 1) / 6

func triangle(n int64) int64 {
	if n < 1 {
		return 0
	}
	return n * (n + 1) / 2
}

func solve(m int64) int64 {
	inv, ways, excess := make([]int64, m/2+2), make([]int64, m+2), make([]int64, m+2)
	inv[1] = 1
	for k := int64(2); k <= m/2; k++ {
		inv[k] = mod - mod/k*inv[mod%k]%mod
	}

	// W[2k] comes from two adjacent diagonal coefficients.
	prev, curr := int64(0), int64(1)
	for k := int64(1); k <= m/2; k++ {
		next := (10*(2*k-1)*curr - 64*(k-1)*prev) % mod * inv[k] % mod
		ways[2*k] = (next - 4*curr) % mod * inv6 % mod
		if k >= 2 {
			ways[2*k-1] = (ways[2*k] - 4*ways[2*k-2]) % mod * inv3 % mod
		}
		prev, curr = curr, next
	}

	var total, mixed int64
	var base [2]int64
	for u := int64(1); u < m; u++ {
		total = (2*total + triangle(u)) % mod
		for c := int64(0); c <= 1; c++ {
			base[c] = (2*base[c] + 2*triangle(u-c) + u*u) % mod
		}
		excess[u+1] = (2*excess[u-1] + triangle(u-1)) % mod
		s := m - 1 - u
		c := 1 - s%2
		mixed = (mixed + ways[s]*(base[c]-excess[u+c])) % mod
	}
	return (6*(total+mixed)%mod + mod) % mod
}

func main() {
	fmt.Println(solve(9898))
}
