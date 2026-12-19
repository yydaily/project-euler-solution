package main

import (
	"fmt"
	"math"
)

func solve(n int) int {
	root := int(math.Sqrt(float64(n)))
	factor, base := make([]int, n+1), make([]int, n+1)
	price, owner := make([]int, n+1), make([]int, n+1)
	row, gain := make([]int, root+1), make([][]int, root+1)
	var small, large []int
	total := 1
	for p := 2; p <= n; p++ {
		if factor[p] != 0 {
			continue
		}
		for x := p; x <= n; x += p {
			factor[x] = p
		}
		power := p
		for power <= n/p {
			power *= p
		}
		base[p] = power
		total += power
		if p <= root {
			small = append(small, p)
		} else {
			large = append(large, p)
		}
	}
	// Columns are large primes. Each row has a private zero-gain column.
	for _, p := range small {
		gain[p] = make([]int, n/p+1)
		for _, q := range large {
			if q > n/p {
				break
			}
			x := p * q
			for x <= n/p {
				x *= p
			}
			gain[p][q] = max(0, x-base[p]-q)
			row[p] = max(row[p], gain[p][q])
		}
	}
	// Store slack + 1, reserving 0 for unseen and -1 for visited columns.
	parent, slack := make([]int, n+1), make([]int, n+1)
	for _, p := range small {
		owner[0] = p
		var seen, active []int
		j := 0
		for owner[j] != 0 {
			seen = append(seen, j)
			slack[j] = -1
			i := owner[j]
			for q := i; q < len(gain[i]); q++ {
				if q != i && gain[i][q] == 0 || slack[q] < 0 {
					continue
				}
				gap := row[i] + price[q] - gain[i][q]
				if slack[q] == 0 || gap+1 < slack[q] {
					if slack[q] == 0 {
						active = append(active, q)
					}
					slack[q], parent[q] = gap+1, j
				}
			}
			delta := n + 1
			for _, q := range active {
				if slack[q] > 0 && slack[q]-1 < delta {
					delta, j = slack[q]-1, q
				}
			}
			for _, q := range seen {
				row[owner[q]] -= delta
				price[q] += delta
			}
			for _, q := range active {
				if slack[q] > 0 {
					slack[q] -= delta
				}
			}
		}
		for j != 0 {
			owner[j] = owner[parent[j]]
			j = parent[j]
		}
		for _, q := range active {
			slack[q] = 0
		}
	}
	// Check the matching's upper bound against every integer, even multi-prime ones.
	for _, p := range small {
		price[p] = row[p]
	}
	upper := 1
	for p := 2; p <= n; p++ {
		if owner[p] != 0 {
			total += gain[owner[p]][p]
		}
		upper += base[p] + price[p]
		budget := 0
		for t := p; t > 1; {
			q := factor[t]
			budget += base[q] + price[q]
			for t%q == 0 {
				t /= q
			}
		}
		if budget < p {
			panic("insufficient budget")
		}
	}
	if total != upper {
		panic("uncertified matching")
	}
	return total
}
func main() { fmt.Println(solve(200000)) }
