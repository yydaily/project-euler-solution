package main

import (
	"fmt"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
func solve(m int) int {
	square, part := make([]int, 4*m*m+1), make([]int, m+1)
	g := make([][]int, m+1)
	for i := 1; 2*i*i <= 4*m*m; i++ {
		square[2*i*i] = 1
	}
	for a := 1; a <= m; a++ {
		g[a] = make([]int, m+1)
		for t := 1; t <= m; t++ {
			g[a][t] = gcd(a, t)
		}
	}
	total := 0
	for a := 1; a <= m; a++ {
		for c := a; c <= m; c++ {
			// Twice the interior count is part[b]+part[d]+2.
			for t := a; t <= m; t++ {
				part[t] = (a+c)*t - g[a][t] - g[c][t]
			}
			// Keep (a,c) <= (b,d) lexicographically, doubling distinct pairs.
			ways := square[part[a]+part[c]+2]
			if a != c {
				ways *= 2
			}
			for d := c + 1; d <= m; d++ {
				ways += 4 * square[part[a]+part[d]+2]
			}
			for b := a + 1; b <= m; b++ {
				ways += 2 * square[2*part[b]+2]
				for d := b + 1; d <= m; d++ {
					ways += 4 * square[part[b]+part[d]+2]
				}
			}
			total += ways
			if a != c {
				total += ways
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(100)) }
