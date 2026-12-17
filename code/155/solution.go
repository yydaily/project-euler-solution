package main

import "fmt"

type fraction struct{ p, q int }

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	const limit = 18
	layers := make([][]fraction, limit+1)
	layers[1] = []fraction{{1, 1}}
	seen := map[fraction]bool{{1, 1}: true}
	for n := 2; n <= limit; n++ {
		for i := 1; i <= n/2; i++ {
			for _, x := range layers[i] {
				for _, y := range layers[n-i] {
					p, q := x.p*y.q+x.q*y.p, x.q*y.q
					factor := gcd(p, q)
					p, q = p/factor, q/factor
					if p > q {
						p, q = q, p
					}
					key := fraction{p, q}
					if seen[key] {
						continue
					}
					seen[key] = true
					if n < limit {
						layers[n] = append(layers[n], key, fraction{q, p})
					}
				}
			}
		}
	}
	// Only unit capacitance is its own reciprocal.
	fmt.Println(2*len(seen) - 1)
}
