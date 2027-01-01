package main

import (
	"fmt"
	"math"
)

const cut = 25000000

func inverse(a, n int64) int64 {
	x, y, b := int64(1), int64(0), n
	for b > 0 {
		q := a / b
		a, b = b, a-q*b
		x, y = y, x-q*y
	}
	return (x + n) % n
}

// All prime factors of x are 1 modulo 4.
func mobius(x int64) int64 {
	sign := int64(1)
	for p := int64(5); p*p <= x; p += 4 {
		if x%p != 0 {
			continue
		}
		x /= p
		if x%p == 0 {
			return 0
		}
		sign = -sign
	}
	if x > 1 {
		return -sign
	}
	return sign
}

func solve(n int64) int64 {
	side := n/cut + 1
	bound := side * side
	size := max(cut, bound)
	// Odd numbers only. 2 means unvisited, -2 means a prime factor 3 mod 4.
	slots := (size + 1) / 2
	mu := make([]int8, slots)
	for i := range mu {
		mu[i] = 2
	}
	mu[0] = 1
	for p := int64(3); p <= size; p += 2 {
		if mu[p/2] != 2 {
			continue
		}
		if p%4 == 3 {
			for i := p / 2; i < slots; i += p {
				mu[i] = -2
			}
		} else {
			for i := p / 2; i < slots; i += p {
				if mu[i] == 2 {
					mu[i] = -1
				} else if mu[i] != -2 {
					mu[i] = -mu[i]
				}
			}
			for i := p * p / 2; i < slots; i += p * p {
				if mu[i] != -2 {
					mu[i] = 0
				}
			}
		}
	}
	total := n
	for u := int64(2); u*u < cut; u++ {
		for v := 1 + u%2; v < u; v += 2 {
			d := u*u + v*v
			if d > cut {
				break
			}
			if mu[d/2] == 0 || mu[d/2] == -2 {
				continue
			}
			r := v * inverse(u, d) % d
			h := (r*r + 1) / d * r % d
			root := r + d*((h+h%2*d)/2)
			hits, rem := 2*(n/(d*d)), n%(d*d)
			if root <= rem {
				hits++
			}
			if d*d-root <= rem {
				hits++
			}
			total += int64(mu[d/2]) * hits
		}
	}
	// Convergents of sqrt(m) with norm -1.
	for m := int64(2); m <= bound; m++ {
		odd := m
		if m%2 == 0 {
			odd = m / 2
		}
		if m%4 == 0 || mu[odd/2] == -2 {
			continue
		}
		s := int64(math.Sqrt(float64(m)))
		if s*s == m {
			continue
		}
		a, b, c := s, int64(0), int64(1)
		x0, x, y0, y := int64(1), s, int64(0), int64(1)
		negative := true
		for x <= n {
			b = c*a - b
			c = (m - b*b) / c
			if c == 1 && negative && y > cut {
				total += mobius(y)
			}
			a = (s + b) / c
			x0, x = x, a*x+x0
			y0, y = y, a*y+y0
			negative = !negative
		}
	}
	return total
}

func main() {
	fmt.Println(solve(123567101113))
}
