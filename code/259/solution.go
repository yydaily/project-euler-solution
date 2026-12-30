package main

import "fmt"

type fraction struct{ p, q int64 }

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func main() {
	var dp [9][10]map[fraction]struct{}
	for length := 1; length <= 9; length++ {
		for l := 0; l+length <= 9; l++ {
			r := l + length
			var number int64
			for i := l + 1; i <= r; i++ {
				number = number*10 + int64(i)
			}
			values := map[fraction]struct{}{{number, 1}: {}}
			dp[l][r] = values
			add := func(p, q int64) {
				// Only the complete expression must be a positive integer.
				if length == 9 {
					if p%q == 0 && p/q > 0 {
						values[fraction{p / q, 1}] = struct{}{}
					}
					return
				}
				// For non-integers only multiplication or a reciprocal can work.
				if length == 8 {
					digit := int64(9)
					if l != 0 {
						digit = 1
					}
					if digit*p%q != 0 && (l == 0 || digit*q%p != 0) {
						return
					}
				}
				g := gcd(p, q)
				if q < 0 {
					g = -g
				}
				values[fraction{p / g, q / g}] = struct{}{}
			}
			for k := l + 1; k < r; k++ {
				for x := range dp[l][k] {
					for y := range dp[k][r] {
						a, b, c, d := x.p, x.q, y.p, y.q
						add(a*d+b*c, b*d)
						add(a*d-b*c, b*d)
						add(a*c, b*d)
						if c != 0 {
							add(a*d, b*c)
						}
					}
				}
			}
		}
	}
	var total int64
	for f := range dp[0][9] {
		total += f.p
	}
	fmt.Println(total)
}
