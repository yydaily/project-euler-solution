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
			}
			for i := start; i < start+size; i++ {
				masks = append(masks, masks[i]|bit)
				weights = append(weights, weights[i]*int64(p)%mod)
				weights[i] = weights[i] * int64(mod+1-p) % mod
			}
			start += size
			bit *= 2
		}
	}
	two := make([]int64, n+1)
	two[0] = 1
	for i := 1; i <= n; i++ {
		two[i] = two[i-1] * 2 % mod
	}
	prefix := make([]int, n+1)
	var total int64
	for t, mask := range masks {
		for i := 1; i <= n; i++ {
			prefix[i] = prefix[i-1]
			if need[i]&^mask == 0 {
				prefix[i] += smooth[i]
			}
		}
		value := weights[t] * two[prefix[n]] % mod
		for _, p := range large {
			factor := (1 + int64(p)*(two[prefix[n/p]]-1)) % mod
			value = value * factor % mod
		}
		total = (total + value) % mod
	}
	return total
}

func main() {
	fmt.Println(solve(800))
}
