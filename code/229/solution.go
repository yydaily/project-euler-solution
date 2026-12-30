package main

import (
	"fmt"
	"math"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func squareCount(root int) int {
	matches := make([]int, root+1)
	for _, k := range []int{1, 2, 3, 7} {
		// Reduced denominators of rational points on X^2 + kY^2 = 1.
		seen := make([]bool, root+1)
		bound := 2 * k * root
		for v := 1; k*v*v <= bound; v++ {
			kvv := k * v * v
			for u := 1; u*u+kvv <= bound; u++ {
				if u*u == kvv || gcd(u, v) != 1 {
					continue
				}
				den := u*u + kvv
				step := den / gcd(den, gcd(u*u-kvv, 2*u*v))
				if step <= root && !seen[step] {
					for i := step; i <= root; i += step {
						seen[i] = true
					}
				}
			}
		}
		for i := 1; i <= root; i++ {
			if seen[i] {
				matches[i]++
			}
		}
	}
	count := 0
	for _, m := range matches {
		if m == 4 {
			count++
		}
	}
	return count
}

func solve(limit int) int {
	root := int(math.Sqrt(float64(limit)))
	total := squareCount(root)
	composite := make([]bool, root+1)
	var factors []int
	for p := 2; p <= root; p++ {
		if composite[p] {
			continue
		}
		for i := p * p; i <= root; i += p {
			composite[i] = true
		}
		if 168%p == 0 {
			continue
		}
		step := p
		if r := p % 168; r == 1 || r == 25 || r == 121 {
			step = p * p
		}
		factors = append(factors, step)
	}
	for _, r := range []int{1, 25, 121} {
		if r > limit {
			continue
		}
		skip := make([]bool, (limit-r)/168+1)
		skip[0] = r == 1
		for _, step := range factors {
			// The first multiple in this residue class is at most 168*step.
			first := int64(step)
			for first%168 != int64(r) {
				first += int64(step)
			}
			for i := int(first / 168); i < len(skip); i += step {
				skip[i] = true
			}
		}
		// Count entire intervals where floor(sqrt(limit / d)) equals t.
		end := len(skip)
		for t := 1; end > 0; t++ {
			cutoff := limit / (t + 1) / (t + 1)
			start := (cutoff + 168 - r) / 168
			count := 0
			for _, excluded := range skip[start:end] {
				if !excluded {
					count++
				}
			}
			total += t * count
			end = start
		}
	}
	return total
}

func main() { fmt.Println(solve(2_000_000_000)) }
