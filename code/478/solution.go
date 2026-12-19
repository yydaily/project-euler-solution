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
	var half, bad int64
	for q := 1; q <= n; q++ {
		// Every primitive direction of span q has the same multiplicity.
		var size int64
		limit := n / q
		for d := 1; d <= limit; d++ {
			if mu[d] == 0 {
				continue
			}
			t := int64(limit / d)
			size += int64(mu[d]) * (int64(n/d+1)*t - int64(q)*t*(t+1)/2)
		}
		half = (half + 3*int64(phi[q])*(size%period)) % period
		bad = (bad + 6*int64(phi[q])*(1-power(period-size%period))) % mod
	}
	choices := power(half)
	return ((2*choices*choices-1-bad*choices)%mod + mod) % mod
}

func main() { fmt.Println(solve(10000000)) }
