package main

import (
	"fmt"
	"math"
)

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func count(limit int64) int64 {
	capNorm := int64(math.Sqrt(float64(limit)))
	bound := int(math.Sqrt(float64(capNorm)))
	factor, blocked := make([]int, bound+1), make([]int, bound+1)
	for p := 2; p <= bound; p++ {
		if factor[p] != 0 {
			continue
		}
		for k := p; k <= bound; k += p {
			factor[k] = p
		}
	}
	var total int64
	for m := 1; m <= bound; m++ {
		last := int(math.Sqrt(float64(capNorm - int64(m*m))))
		if last >= 2*m {
			last = 2*m - 1
		}
		for k := m; k > 1; {
			p := factor[k]
			for n := p; n <= last; n += p {
				blocked[n] = m
			}
			for k%p == 0 {
				k /= p
			}
		}
		// The strict ratio bounds give 3n < m or m < n < 2m.
		for band := 0; band < 2; band++ {
			first, end := m+1, last
			if band == 0 {
				first = 1 + m%2
				if (m-1)/3 < end {
					end = (m - 1) / 3
				}
			}
			for n := first; n <= end; n += 2 {
				if blocked[n] == m || (2*m-n)%5 == 0 {
					continue
				}
				u, v := int64(m*m-n*n), int64(2*m*n)
				base := abs((2*u-v)*(u+2*v)) / 2
				total += limit / base
			}
		}
	}
	return total
}

func main() { fmt.Println(count(100_000_000_000_000_000)) }
