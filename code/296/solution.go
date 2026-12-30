package main

import "fmt"

// Sum floor((a*i + b) / m) for 0 <= i < n.
func floorSum(n, m, a, b int) int64 {
	var total int64
	for {
		total += int64(n)*int64(n-1)/2*int64(a/m) + int64(n)*int64(b/m)
		a, b = a%m, b%m
		y := a*n + b
		if y < m {
			return total
		}
		n, b = y/m, y%m
		a, m = m, a
	}
}

func solve(limit int) int64 {
	if limit < 6 {
		return 0
	}
	bound := limit / 3
	mu := make([]int, bound+1)
	mu[1] = 1
	for d := 1; d <= bound; d++ {
		for i := 2 * d; i <= bound; i += d {
			mu[i] -= mu[d]
		}
	}
	for d := 1; d <= bound; d++ {
		mu[d] += mu[d-1]
	}
	var total int64
	for t := 2; t <= bound; t++ {
		capacity := limit / t
		for g := 2; 3*g <= 2*capacity; g++ {
			// Group consecutive k with the same upper bound on d.
			for high := g / 2; high > 0; {
				d := capacity / (2*g - high)
				if d == 0 {
					break
				}
				low := max(1, 2*g-capacity/d)
				if mu[d] != 0 {
					total += int64(mu[d]) * floorSum(high-low+1, g, t, g*(t/2+1)-high*t)
				}
				high = low - 1
			}
		}
	}
	return total
}

func main() { fmt.Println(solve(100000)) }
