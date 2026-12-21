package main

import (
	"fmt"
)

const mod int64 = 1000000007

func windows(l int64) int64 {
	if l < 5 {
		return 0
	}
	return ((l - 4) % mod) * ((l - 3) % mod) % mod * 500000004 % mod
}
func chain(n, y, m, sign int64) int64 {
	x, l := int64(1), int64(2)
	for y <= (n-sign*x)/m {
		x, y = y, m*y+sign*x
		l++
	}
	return windows(l)
}
func solve(n int64) int64 {
	r := int64(1)
	for r <= n/r/r/r {
		r++
	}
	phi := make([]int64, r)
	for i := range phi {
		phi[i] = int64(i)
	}
	total := windows(n)
	for m := int64(2); m <= r; m++ {
		if m < r {
			if phi[m] == m {
				for i := m; i < r; i += m {
					phi[i] -= phi[i] / m
				}
			}
			for q := n / m / m / m / m; q > 0; q /= m {
				total = (total + q%mod*phi[m]) % mod
			}
		}
		total += chain(n, m, m, 1)
		if m >= 3 {
			total += chain(n, m, m, -1)
		}
	}
	for y := int64(2); y <= 3; y++ {
		total += chain(n, y, y+1, -1) + chain(n, y, y-1, 1)
	}
	for q := n / 54; q > 0; q /= 3 {
		total++
	}
	for _, x := range []int64{6, 9, 9, 12, 16, 20, 48, 60, 9, 16} {
		if x <= n {
			total++
		}
	}
	return total % mod
}
func main() { fmt.Println(solve(1000000000000000000)) }
