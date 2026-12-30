package main

import (
	"fmt"
	"math"
)

const mod = 100_000_000

func power(x, n int64) int64 {
	v := int64(1)
	for ; n != 0; n >>= 1 {
		if n&1 != 0 {
			v = v * x % mod
		}
		x = x * x % mod
	}
	return v
}

func sums(n int64, j int) int64 {
	r := n % (6 * mod)
	if j == 0 {
		return r % mod
	}
	if j == 1 {
		return r * (r + 1) / 2 % mod
	}
	return r * (r + 1) % (6 * mod) * (2*r + 1) % (6 * mod) / 6
}

func weighted(n int64, j int) int64 {
	p, x := power(2, n), n%mod
	value := p - 1
	if j == 1 {
		value = (x-1)*p + 1
	}
	if j == 2 {
		value = (x*x-2*x+3)%mod*p - 3
	}
	return (value - sums(n, j)) % mod
}

func solve(n int64) int64 {
	bound := min(n, 6_000_000)
	cutoff := n / (bound + 1)
	h := make([]int64, bound+1)
	p := int64(1)
	for i := int64(1); i <= bound; i++ {
		h[i] = p - 1
		p = 2 * p % mod
	}
	composite := make([]bool, bound+1)
	for d := int64(2); d <= bound/2; d++ {
		if composite[d] {
			continue
		}
		for i := bound / d; i >= 1; i-- {
			h[i*d] = (h[i*d] - h[i]) % mod
			if i > 1 {
				composite[i*d] = true
			}
		}
	}
	side := (n + 1) % mod
	answer := power(power(2, n+1), n+1) - 1 - side*side
	answer -= 2 * side * ((side*weighted(n, 0) - weighted(n, 1)) % mod)
	small := make([]int64, bound+1)
	large := make([]int64, cutoff+1)
	for j := 0; j < 3; j++ {
		for i := int64(1); i <= bound; i++ {
			if j > 0 {
				h[i] = h[i] * i % mod
			}
			small[i] = (small[i-1] + h[i]) % mod
		}
		prefix := func(t int64) int64 {
			if t <= bound {
				return small[t]
			}
			return large[n/t]
		}
		for k := cutoff; k > 0; k-- {
			x := n / k
			sum := weighted(x, j)
			root := int64(math.Sqrt(float64(x)))
			atRoot := sums(root, j)
			// Pair the two sides of i*d <= x, sharing one quotient per index.
			for i := int64(1); i <= root; i++ {
				q := x / i
				if i > 1 {
					var value int64
					if k*i <= cutoff {
						value = large[k*i]
					} else {
						value = small[q]
					}
					coeff := int64(1)
					if j == 1 {
						coeff = i
					} else if j == 2 {
						coeff = i * i % mod
					}
					sum -= coeff * value
				}
				sum = (sum - h[i]*(sums(q, j)-atRoot)) % mod
			}
			large[k] = sum
		}
		previous := int64(0)
		for l := int64(1); l <= n; {
			q := n / l
			r := n / q
			current := prefix(r)
			a, b := side*(q%mod)%mod, sums(q, 1)
			factor := a * a
			if j == 1 {
				factor = -2 * a * b
			} else if j == 2 {
				factor = b * b
			}
			answer = (answer - 2*(factor%mod)*(current-previous)) % mod
			previous = current
			l = r + 1
		}
	}
	return (answer + mod) % mod
}

func main() { fmt.Println(solve(100_000_000_000)) }
