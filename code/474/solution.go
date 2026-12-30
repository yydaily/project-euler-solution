package main

import "fmt"

func solve(n, digits int) int64 {
	const mod = 10000000000000061
	m, twos := 10, 0
	for m <= digits {
		m *= 10
	}
	for m%2 == 0 && digits%2 == 0 {
		m /= 2
		digits /= 2
		twos++
	}
	var units []int
	for i := 1; i < m; i++ {
		if i%5 != 0 && (m%2 != 0 || i%2 != 0) {
			units = append(units, i)
		}
	}
	data := [3][]int64{make([]int64, m), make([]int64, m), make([]int64, m)}
	data[0][digits] = 1
	composite := make([]bool, n+1)
	bound := 1 // Each entry is below bound * mod.
	for p := 2; p <= n; p++ {
		if composite[p] {
			continue
		}
		if p <= n/p {
			for k := p * p; k <= n; k += p {
				composite[k] = true
			}
		}
		if p == 5 {
			continue
		}
		terms := 1
		for q := n / p; q > 0; q /= p {
			terms += q
		}
		if p == 2 {
			terms -= twos
			if terms <= 0 {
				return 0
			}
			if m%2 == 0 {
				continue
			}
		}
		if bound*terms > 900 {
			for _, i := range units {
				data[0][i] %= mod
			}
			bound = 1
		}
		if terms <= 900 {
			bound *= terms
		}
		shift, bit := p%m, 1
		for 2*bit <= terms {
			bit *= 2
		}
		row := 0
		for bit /= 2; bit > 0; bit /= 2 {
			// Double the exponent range and append one term for a set bit.
			out := 1 + row%2
			square := shift * shift % m
			extra := terms&bit != 0
			for _, i := range units {
				v := data[row][i] + data[row][i*shift%m]
				if extra {
					v += data[0][i*square%m]
				}
				if terms > 900 {
					v %= mod
				}
				data[out][i] = v
			}
			shift = square
			if extra {
				shift = shift * (p % m) % m
			}
			row = out
		}
		data[0], data[row] = data[row], data[0]
	}
	return data[0][1] % mod
}

func main() { fmt.Println(solve(1000000, 65432)) }
