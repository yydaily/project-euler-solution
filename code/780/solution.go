package main

import (
	"fmt"
	"math"
)

const mod int64 = 1000000007
const p, q int64 = 708158977, 408855776

func divisorSum(n int64) int64 {
	var sum int64
	i := int64(1)
	for ; i*i <= n; i++ {
		sum += n / i
	}
	return 2*sum - (i-1)*(i-1)
}
// Sum floor(p*c*i/q) over 1 <= i <= n.
func floors(n, c int64) int64 {
	n++
	a, b, m := p*c, int64(0), q
	var total int64
	for {
		total += n*(n-1)/2*(a/m) + n*(b/m)
		a %= m
		b %= m
		y := a*n + b
		if y < m {
			return total
		}
		n, b = y/m, y%m
		a, m = m, a
	}
}
func strips(m int64) int64 {
	limit := m * q / p
	r := int64(math.Sqrt(float64(limit)))
	mu := make([]int64, r+2)
	mu[1] = 1
	for i := int64(1); i <= r; i++ {
		for j := 2 * i; j <= r; j += i {
			mu[j] -= mu[i]
		}
	}
	var total int64
	for h := int64(1); h <= r; h++ {
		if mu[h] == 0 {
			continue
		}
		for g := int64(1); g <= r/h; g++ {
			t := limit / (g * g * h * h)
			for a := int64(1); a*a <= t; a++ {
				c, last := g*h*h*a, t/a
				count := 2*(last-a) + 1
				weight := 2*(floors(last, c)-floors(a-1, c)) - p*c*a/q
				total += mu[h] * (count*(m/g) - weight)
			}
		}
	}
	return total
}
func correction(x int64) int64 {
	small := int64(math.Sqrt(float64(x)))
	cache := make([]int64, small+1)
	for i := int64(1); i <= small; i++ {
		cache[i] = divisorSum(i)
	}
	blocked := make([]int64, small+1)
	total := divisorSum(x)
	for v := int64(1); 3*v*v < x; v++ {
		// Mark all numbers sharing a prime with this row, using v as the stamp.
		w := v
		for d := int64(2); w > 1; d++ {
			if d*d > w {
				d = w
			}
			if w%d != 0 {
				continue
			}
			for j := v + d; j <= small; j += d {
				blocked[j] = v
			}
			for w%d == 0 {
				w /= d
			}
		}
		for u := v + 1; u*u+u*v+v*v <= x; u++ {
			if (u-v)%3 == 0 || blocked[u] == v {
				continue
			}
			k := x / (u*u + u*v + v*v)
			if k <= small {
				total += 2 * cache[k]
			} else {
				total += 2 * divisorSum(k)
			}
		}
	}
	return total
}
func solve(n int64) int64 {
	m := n / 2
	result := 2*divisorSum(m) + 4*(strips(m)%mod-correction(n/4))
	return (result%mod + mod) % mod
}
func main() { fmt.Println(solve(1000000000)) }
