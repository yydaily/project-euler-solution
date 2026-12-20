package main

import (
	"fmt"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func descendants(p, q, r, limit int64) int64 {
	var count int64
	for {
		count++
		gap := q - p
		if 7*r-5*gap > limit {
			return count
		}
		if 7*r+5*gap <= limit {
			if gap != 0 {
				step := 2 * (r + gap)
				count += descendants(step-q, step+p, step+r, limit)
			}
			if 7*r+5*(p+q) <= limit {
				step := 2 * (r + p + q)
				count += descendants(step-q, step-p, step+r, limit)
			}
		}
		// Continue along the cheapest branch without growing the stack.
		step := 2 * (r - gap)
		p, q, r = step-p, step+q, step+r
	}
}
func solve(m, limit int64) int64 {
	var total int64
	for q := int64(0); q <= max(1, m/2); q++ {
		for p := int64(0); p <= q; p++ {
			for r := max(1, p+q); r*r <= p*p+q*q+m; r++ {
				if p+q+r > limit || gcd(gcd(p, q), r) != 1 {
					continue
				}
				if p > 0 {
					total++
				}
				for i, x := range []int64{p, -p} {
					if i > 0 && x == 0 {
						continue
					}
					for j, y := range []int64{q, -q} {
						if (j > 0 && y == 0) || (p == q && x > y) {
							continue
						}
						step := 2 * (r - x - y)
						if step > 0 && x+y+r+3*step <= limit {
							total += descendants(step+min(x, y), step+max(x, y), step+r, limit)
						}
					}
				}
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(100, 100_000_000)) }
