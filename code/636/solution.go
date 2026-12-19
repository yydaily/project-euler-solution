package main

import (
	"fmt"
	"slices"
)

const mod = 1000000007

func patterns() map[string]int64 {
	weights := []byte{2, 2, 3, 3, 3, 4, 4, 4, 4}
	var sums [10]byte
	var sizes [10]int64
	out := make(map[string]int64)
	var visit func(int, int, int64)
	visit = func(i, groups int, coefficient int64) {
		if i == len(weights) {
			key := append([]byte{1}, sums[:groups]...)
			slices.Sort(key)
			out[string(key)] += coefficient
			return
		}
		for j := 0; j < groups; j++ {
			sums[j] += weights[i]
			sizes[j]++
			visit(i+1, groups, -coefficient*(sizes[j]-1))
			sizes[j]--
			sums[j] -= weights[i]
		}
		sums[groups] = weights[i]
		sizes[groups] = 1
		visit(i+1, groups+1, coefficient)
	}
	visit(0, 0, 1)
	return out
}
func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
func power(x int64, e int) int64 {
	v := int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			v = v * x % mod
		}
		x = x * x % mod
	}
	return v
}
func solve(n int) int64 {
	freq := make(map[int]int)
	composite := make([]bool, n+1)
	for p := 2; p <= n; p++ {
		if composite[p] {
			continue
		}
		if p <= n/p {
			for i := p * p; i <= n; i += p {
				composite[i] = true
			}
		}
		e := 0
		for x := n / p; x > 0; x /= p {
			e += x
		}
		freq[e]++
	}
	var inverse [11]int64
	for i := 1; i <= 10; i++ {
		inverse[i] = power(int64(i), mod-2)
	}
	var total int64
	for key, ways := range patterns() {
		period := 1
		for _, w := range []byte(key) {
			period = period / gcd(period, int(w)) * int(w)
		}
		length := period * len(key)
		dp := make([]int64, length)
		dp[0] = 1
		for _, w := range []byte(key) {
			for i := int(w); i < length; i++ {
				dp[i] = (dp[i] + dp[i-int(w)]) % mod
			}
		}
		// Forward differences within each residue class.
		for start := period; start < length; start += period {
			for i := length - 1; i >= start; i-- {
				dp[i] = (dp[i] + mod - dp[i-period]) % mod
			}
		}
		for e, count := range freq {
			t := e / period
			value, choose := int64(0), int64(1)
			for i, j := e%period, 0; i < length && j <= t; i, j = i+period, j+1 {
				value = (value + choose*dp[i]) % mod
				choose = choose * int64(t-j) % mod * inverse[j+1] % mod
			}
			ways = ways * power(value, count) % mod
		}
		total = (total + ways + mod) % mod
	}
	return total * power(2*6*24, mod-2) % mod
}
func main() { fmt.Println(solve(1000000)) }
