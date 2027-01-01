package main

import (
	"fmt"
)

const mod int64 = 1000000007

func prime(p int) bool {
	for d := 2; d*d <= p; d++ {
		if p%d == 0 {
			return false
		}
	}
	return true
}

func total(n int) int64 {
	p := n + 1
	for p <= 32 || !prime(p) {
		p += n
	}
	inv := make([]int, p)
	inv[1] = 1
	for i := 2; i < p; i++ {
		inv[i] = p - (p/i)*inv[p%i]%p
	}
	var roots [][]int
	for x := 2; x < p; x++ {
		// Inverse roots give the same grouping of chords.
		if x >= inv[x] {
			continue
		}
		z := make([]int, n)
		z[0] = 1
		order, v := 1, x
		for order < n && v != 1 {
			z[order] = v
			order++
			v = v * x % p
		}
		if order == n && v == 1 {
			roots = append(roots, z)
		}
	}
	hits := make([]int64, n+1)
	for d := 2; d <= n/2; d++ {
		f := make([][]int, n)
		for i := 1; i < n; i++ {
			if i == d {
				continue
			}
			f[i] = make([]int, len(roots))
			for t, z := range roots {
				f[i][t] = (1 + p - z[i]) * inv[(z[d]+p-z[i])%p] % p
			}
		}
		groups := make(map[string]int)
		for i := 1; i < d; i++ {
			for j := d + 1; j < n; j++ {
				key := make([]rune, len(roots))
				for t := range roots {
					key[t] = rune(f[i][t] * f[j][t] % p)
				}
				groups[string(key)]++
			}
		}
		copies := n
		if 2*d == n {
			copies = n / 2
		}
		for _, count := range groups {
			hits[count+1] += int64(copies)
		}
	}
	fact := make([]int64, n)
	fact[0] = 1
	for i := 1; i < n; i++ {
		fact[i] = fact[i-1] * int64(i) % mod
	}
	var result int64
	for k := 2; k <= n/2; k++ {
		choose, weight := int64(k), int64(0)
		for s := 2; s <= k; s++ {
			choose = choose * int64(k-s+1) / int64(s)
			ways := (int64(1) << (s - 1)) * fact[n-s-1] % mod
			term := ways * choose % mod * int64(s-1) % mod
			if s%2 == 0 {
				weight += term
			} else {
				weight -= term
			}
		}
		result = (result + hits[k]/int64(k)*(weight%mod)) % mod
	}
	return (result + mod) % mod
}

func solve() int64 {
	var answer int64
	for n := 3; n <= 60; n++ {
		answer += total(n)
	}
	return answer % mod
}

func main() {
	fmt.Println(solve())
}
