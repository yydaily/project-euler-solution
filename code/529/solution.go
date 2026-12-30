package main

import (
	"fmt"
	"slices"
)

const mod int64 = 1000000007

type state struct{ mask, gap int }

func sequence() []int64 {
	states := []state{{1, 0}}
	ids := map[state]int{states[0]: 0}
	var edges [][]int
	for i := 0; i < len(states); i++ {
		s := states[i]
		var row []int
		for d := 0; d <= 9 && d+s.gap <= 10; d++ {
			m := s.mask << d
			key := state{(m & 1023) | 1, s.gap + d}
			if m&1024 != 0 {
				key.gap = 0
			}
			if _, ok := ids[key]; !ok {
				ids[key] = len(states)
				states = append(states, key)
			}
			row = append(row, ids[key])
		}
		edges = append(edges, row)
	}
	dp, values := make([]int64, len(states)), make([]int64, 2*len(states))
	dp[0] = 1
	for i := range values {
		next := make([]int64, len(states))
		for j, s := range states {
			v := dp[j] % mod
			if s.gap == 0 {
				values[i] += v
			}
			for _, dest := range edges[j] {
				next[dest] += v
			}
		}
		values[i] %= mod
		dp = next
	}
	return values
}
func inverse(x int64) int64 {
	a := int64(1)
	for e := mod - 2; e > 0; e >>= 1 {
		if e&1 != 0 {
			a = a * x % mod
		}
		x = x * x % mod
	}
	return a
}

// Berlekamp-Massey with constant coefficient one.
func recurrence(v []int64) []int64 {
	c, old := make([]int64, len(v)+1), make([]int64, 1)
	c[0], old[0] = 1, 1
	degree, shift, last := 0, 1, int64(1)
	for i, delta := range v {
		for j := 1; j <= degree; j++ {
			delta = (delta + c[j]*v[i-j]) % mod
		}
		if delta != 0 {
			factor := delta * inverse(last) % mod
			var saved []int64
			if 2*degree <= i {
				saved = slices.Clone(c[:degree+1])
			}
			for j := shift; j-shift < len(old) && j < len(c); j++ {
				c[j] = (c[j] + mod - factor*old[j-shift]%mod) % mod
			}
			if 2*degree <= i {
				degree, old, last, shift = i+1-degree, saved, delta, 0
			}
		}
		shift++
	}
	coeff := make([]int64, degree)
	for i := range coeff {
		coeff[i] = (mod - c[i+1]) % mod
	}
	return coeff
}
func solve(n int64) int64 {
	v := sequence()
	coeff := recurrence(v)
	k := len(coeff)
	a := make([]int64, 2*k)
	a[0] = 1
	bit := int64(1)
	for bit <= n/2 {
		bit *= 2
	}
	// Reduce x^n modulo the recurrence polynomial.
	for ; bit > 0; bit >>= 1 {
		b := make([]int64, 2*k)
		shift := 0
		if n&bit != 0 {
			shift = 1
		}
		for i, x := range a[:k] {
			if x == 0 {
				continue
			}
			// Each off-diagonal product appears twice in a square.
			diag := 2*i + shift
			b[diag] = (b[diag] + x*x) % mod
			for j := i + 1; j < k; j++ {
				pos := i + j + shift
				b[pos] = (b[pos] + 2*x*a[j]) % mod
			}
		}
		for i := 2*k - 1; i >= k; i-- {
			if b[i] == 0 {
				continue
			}
			for j, y := range coeff {
				b[i-1-j] = (b[i-1-j] + b[i]*y) % mod
			}
		}
		a = b
	}
	total := mod - 1
	for i, x := range a[:k] {
		total = (total + x*v[i]) % mod
	}
	return total
}
func main() { fmt.Println(solve(1000000000000000000)) }
