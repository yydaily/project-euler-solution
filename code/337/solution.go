package main

import "fmt"

const mod = 100000000

func solve(n int) int32 {
	if n < 6 {
		return 0
	}
	phi := make([]int32, n+1)
	for i := 1; i <= n; i++ {
		phi[i] = int32(i)
	}
	for p := 2; p <= n; p++ {
		if phi[p] != int32(p) {
			continue
		}
		for i := p; i <= n; i += p {
			phi[i] -= phi[i] / int32(p)
		}
	}

	// phi(i) < i, so the processed part of phi can store the prefix sums.
	prefix := phi
	for i := 0; i < 6; i++ {
		prefix[i] = 0
	}
	// Every totient here is even. Store the index phi(i)/2.
	tree := make([]int64, n/2+1)
	prefix[6] = 1
	for k := 1; k <= n/2; k *= 2 {
		tree[k] = 1
	}
	for i := 7; i <= n; i++ {
		v := int(phi[i])
		pos := v / 2
		// Count endings with smaller totient, excluding all indices <= v.
		ways := int64(mod - prefix[v])
		for k := pos - 1; k > 0; k &= k - 1 {
			ways += tree[k]
		}
		ways %= mod
		prefix[i] = (prefix[i-1] + int32(ways)) % mod
		for k := pos; k <= n/2; k += k & -k {
			tree[k] += ways
		}
	}
	return prefix[n]
}

func main() { fmt.Println(solve(20000000)) }
