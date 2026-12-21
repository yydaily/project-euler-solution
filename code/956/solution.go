package main

import (
	"fmt"
)

const mod = 999999001

func solve(n, m int) int {
	sums := make([]int, m)
	sums[0] = 1
	for p := 2; p <= n; p++ {
		prime := true
		for j := 2; j*j <= p; j++ {
			if p%j == 0 {
				prime = false
			}
		}
		if !prime {
			continue
		}

		length := 1
		for q := p; q <= n; q *= p {
			for j := q; j <= n; j += q {
				length += (n - j + 1) * (n - j + 2) / 2
			}
		}
		bit := 1
		for bit <= length/2 {
			bit *= 2
		}
		shift, weight := 0, 1
		next, temp := make([]int, m), make([]int, m)
		for ; bit > 0; bit /= 2 {
			for i := range next {
				temp[i] = (next[i] + weight*next[(i+m-shift)%m]) % mod
			}
			next, temp = temp, next
			shift = 2 * shift % m
			weight = weight * weight % mod
			if length&bit != 0 {
				for i := range next {
					next[i] = (next[i] + weight*sums[(i+m-shift)%m]) % mod
				}
				shift = (shift + 1) % m
				weight = weight * p % mod
			}
		}
		sums = next
	}
	return sums[0]
}

func main() {
	fmt.Println(solve(1000, 1000))
}
