package main

import "fmt"

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func inverse(a, mod int64) int64 {
	b, x, y := mod, int64(1), int64(0)
	for b != 0 {
		x, y = y, x-a/b*y
		a, b = b, a%b
	}
	return (x%mod + mod) % mod
}

func solve(limit int64) int64 {
	count, budget := int64(0), limit+1
	// AM-GM on b/2, b/2, c gives b+c >= 3*t.
	for d := int64(1); 5*d*d <= 8*(budget/6)-3; d += 2 {
		square := d * d
		if d < 101 {
			// For fixed d/e = b/t, count h = t/e in one residue class.
			for e := int64(1); 5*e*e <= limit; e++ {
				if gcd(d, e) != 1 {
					continue
				}
				high := (budget*square + 3*e*e) / ((3*e+d)*square + 8*e*e*e)
				first := 3 * inverse(8*e, square) % square
				if first == 0 {
					first = square
				}
				count += (high + square - first) / square
			}
		} else {
			// Large d leaves few possible q = (8*t - 3)/d^2.
			for q := int64(5); q*square <= 8*(budget/6)-3; q += 8 {
				t := (q*square + 3) / 8
				for e := t*d/(budget-3*t) + 1; q*e*e+3*t <= budget; e++ {
					if t%e == 0 && gcd(e, d) == 1 && 3*t+t/e*d+q*e*e <= budget {
						count++
					}
				}
			}
		}
	}
	return count
}

func main() { fmt.Println(solve(110000000)) }
