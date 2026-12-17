package main

import "fmt"

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	const limit = 120_000
	// An edge u < v requires u^2 + uv + v^2 to be a square.
	edges := make([]map[int]bool, limit)
	for m := 2; m*m < 3*limit; m++ {
		for n := 1; n < m && m*(m+2*n) < 3*limit; n++ {
			u, v := m*m-n*n, n*(2*m+n)
			if u >= v || gcd(m, n) != 1 {
				continue
			}
			factor := gcd(u, v) // Either 1 or 3.
			u, v = u/factor, v/factor
			for k := 1; k*(u+v) < limit; k++ {
				if edges[k*u] == nil {
					edges[k*u] = make(map[int]bool)
				}
				edges[k*u][k*v] = true
			}
		}
	}

	sums := make([]bool, limit+1)
	for p, larger := range edges {
		for q := range larger {
			for r := range edges[q] {
				if p+q+r <= limit && larger[r] {
					sums[p+q+r] = true
				}
			}
		}
	}
	total := 0
	for s, found := range sums {
		if found {
			total += s
		}
	}
	fmt.Println(total)
}
