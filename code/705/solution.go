package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod, inverse144 int64 = 1000000007, 506944448
	composite := make([]bool, n)
	for p := 2; p*p < n; p++ {
		if !composite[p] {
			for j := p * p; j < n; j += p {
				composite[j] = true
			}
		}
	}
	var choices, right [10]int64
	var weight [10][10]int64
	for a := 1; a <= 9; a++ {
		for u := 1; u <= a; u++ {
			if a%u == 0 {
				choices[a]++
			}
		}
	}
	// Scale the probability of an inversion by 144.
	for a := 1; a <= 9; a++ {
		for b := 1; b <= 9; b++ {
			for u := 2; u <= a; u++ {
				for v := 1; v < u; v++ {
					if a%u == 0 && b%v == 0 {
						weight[a][b] += 144 / (choices[a] * choices[b])
					}
				}
			}
		}
	}
	var ways, scaled int64 = 1, 0
	for p := n - 1; p >= 2; p-- {
		if composite[p] {
			continue
		}
		for x := p; x > 0; x /= 10 {
			d := x % 10
			if d == 0 {
				continue
			}
			for b := 1; b <= 9; b++ {
				scaled += weight[d][b] * right[b]
			}
			right[d]++
			ways = ways * choices[d] % mod
		}
	}
	return scaled % mod * ways % mod * inverse144 % mod
}
func main() { fmt.Println(solve(100000000)) }
