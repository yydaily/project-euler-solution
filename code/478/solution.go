package main

import "fmt"

const mod int64 = 214358881    // 11^8
const period int64 = 194871710 // phi(11^8)

func power(exponent int64) int64 {
	var result, base int64 = 1, 2
	for exponent > 0 {
		if exponent&1 != 0 {
			result = result * base % mod
		}
		base = base * base % mod
		exponent /= 2
	}
	return result
}

func solve(n int) int64 {
	phi, mu := make([]int32, n+1), make([]int8, n+1)
	for i := 1; i <= n; i++ {
		phi[i] = int32(i)
		mu[i] = 1
	}
	for p := 2; p <= n; p++ {
		if int(phi[p]) != p {
			continue
		}
		for j := p; j <= n; j += p {
			phi[j] -= phi[j] / int32(p)
			mu[j] *= -1
		}
		if p <= n/p {
			for j := p * p; j <= n; j += p * p {
				mu[j] = 0
			}
		}
	}
	// Group Mobius weights by the distinct quotients n / d.
	var quot, coeff []int64
	for d := 1; d <= n; {
		m := n / d
		end := n / m
		var w int64
		for ; d <= end; d++ {
			w += int64(mu[d])
		}
		if w != 0 {
			quot = append(quot, int64(m))
			coeff = append(coeff, w)
		}
	}
	var half, bad int64
	for lo := 1; lo <= n; {
		hi := n / (n / lo)
		// Within this block size decreases by a constant at every step.
		var size, drop int64
		for i, m := range quot {
			if m < int64(lo) {
				break
			}
			t := m / int64(lo)
			tri := t * (t + 1) / 2
			size += coeff[i] * ((m+1)*t - int64(lo)*tri)
			drop += coeff[i] * tri
		}
		inv, ratio := power(period-size%period), power(drop%period)
		for q := lo; q <= hi; q++ {
			half = (half + 3*int64(phi[q])*(size%period)) % period
			bad = (bad + 6*int64(phi[q])*(1-inv)) % mod
			size -= drop
			inv = inv * ratio % mod
		}
		lo = hi + 1
	}
	choices := power(half)
	return ((2*choices*choices-1-bad*choices)%mod + mod) % mod
}

func main() { fmt.Println(solve(10000000)) }
