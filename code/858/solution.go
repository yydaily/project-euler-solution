package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod = 1000000007
	need := make([]int64, n+1)
	masks, weights := []int64{0}, []int64{1}
	composite := make([]bool, n+1)
	smooth := make([]int, n+1)
	for i := range smooth {
		smooth[i] = 1
	}
	var large []int
	positions := make([]int, n+1)
	strides := []int{1}
	bit := int64(1)
	for p := 2; p <= n; p++ {
		if composite[p] {
			continue
		}
		for j := p * p; j <= n; j += p {
			composite[j] = true
		}
		if p*p > n {
			large = append(large, p)
			for j := p; j <= n; j += p {
				smooth[j] = 0
			}
			continue
		}
		size, start := len(masks), 0
		for power := p; power <= n; power *= p {
			for j := power; j <= n; j += power {
				need[j] |= bit
				positions[j] += size
			}
			for i := start; i < start+size; i++ {
				masks = append(masks, masks[i]|bit)
				weights = append(weights, weights[i]*int64(p)%mod)
				weights[i] = weights[i] * int64(mod+1-p) % mod
			}
			start += size
			bit *= 2
		}
		strides = append(strides, len(masks))
	}
	two := make([]int64, n+1)
	two[0] = 1
	for i := 1; i <= n; i++ {
		two[i] = two[i-1] * 2 % mod
	}
	// Prefix sums over exponent vectors give the smooth counts.
	counts := make([]int, len(masks))
	for i := 1; i <= n; i++ {
		counts[positions[i]] += smooth[i]
	}
	for j := 1; j < len(strides); j++ {
		step, block := strides[j-1], strides[j]
		for base := 0; base < len(masks); base += block {
			for i := base + step; i < base+block; i++ {
				counts[i] += counts[i-step]
			}
		}
	}
	limit := 0
	if len(large) > 0 {
		limit = n / large[0]
	}
	factors := make([][]int64, limit+1)
	for q := range factors {
		factors[q] = make([]int64, limit+1)
		for k := range factors[q] {
			factors[q][k] = 1
		}
	}
	for _, p := range large {
		q := n / p
		for k := 1; k <= q; k++ {
			factor := (1 + int64(p)*(two[k]-1)) % mod
			factors[q][k] = factors[q][k] * factor % mod
		}
	}
	var total int64
	for t, mask := range masks {
		value := weights[t] * two[counts[t]] % mod
		seen := 0
		for q := 1; q <= limit; q++ {
			if need[q]&^mask == 0 {
				seen++
			}
			value = value * factors[q][seen] % mod
		}
		total = (total + value) % mod
	}
	return total
}

func main() {
	fmt.Println(solve(800))
}
