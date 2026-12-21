package main

import (
	"fmt"
	"strings"
)

func solve(n int) float64 {
	mu := make([]int8, n+1)
	for i := range mu {
		mu[i] = 2
	}
	mu[1] = 1
	for p := 2; p <= n; p++ {
		if mu[p] != 2 {
			continue
		}
		for j := p; j <= n; j += p {
			if mu[j] == 2 {
				mu[j] = -1
			} else {
				mu[j] = -mu[j]
			}
		}
		if p <= n/p {
			for j := p * p; j <= n; j += p * p {
				mu[j] = 0
			}
		}
	}
	var total, err float64
	for d := 1; d <= n; d++ {
		if mu[d] == 0 {
			continue
		}
		var counts, sums [4]float64
		for i, f := range []int{1, 2, 5, 10} {
			step := int64(d * f)
			r := int64(n) / step
			counts[i] = float64(r)
			sums[i] = float64(step * r * (r + 1) / 2)
		}
		var term float64
		for i, sign := range []float64{1, -1, -1, 1} {
			if i&1 != 0 && d%2 == 0 || i&2 != 0 && d%5 == 0 {
				continue
			}
			c, s := counts[0], sums[0]
			if d == 1 {
				c--
				s--
			}
			if i&1 != 0 {
				c -= counts[1]
				s -= sums[1]
			}
			if i&2 != 0 {
				c -= counts[2]
				s -= sums[2]
			}
			if i == 3 {
				c += counts[3]
				s += sums[3]
			}
			if i == 0 {
				term += 8*s*s - 12*s*c
			}
			term += sign * (4*c*c + 6*s*c - 6*s*s)
		}
		y := float64(mu[d])*term - err
		next := total + y
		err = (next - total) - y
		total = next
	}
	return total / 4
}
func main() { fmt.Println(strings.Replace(fmt.Sprintf("%.9e", solve(1000000)), "e+", "e", 1)) }
