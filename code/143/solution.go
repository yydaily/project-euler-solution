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
	edges := make([][]int, limit)
	for m := 2; m*m < 3*limit; m++ {
		for n := 1; n < m && m*(m+2*n) < 3*limit; n++ {
			u, v := m*m-n*n, n*(2*m+n)
			if u >= v || gcd(m, n) != 1 {
				continue
			}
			factor := gcd(u, v) // Either 1 or 3.
			u, v = u/factor, v/factor
			for k := 1; k*(u+v) < limit; k++ {
				edges[k*u] = append(edges[k*u], k*v)
			}
		}
	}

	sums := make([]bool, limit+1)
	marked := make([]int, limit)
	for p := 1; 3*p < limit; p++ {
		if len(edges[p]) < 2 {
			continue
		}
		// Use p as a stamp so no clearing is needed between vertices.
		for _, r := range edges[p] {
			marked[r] = p
		}
		for _, q := range edges[p] {
			if p+2*q >= limit {
				continue
			}
			for _, r := range edges[q] {
				if marked[r] == p && p+q+r <= limit {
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
