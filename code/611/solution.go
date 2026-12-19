package main

import (
	"fmt"
	"math"
)

func solve(n int64) int64 {
	root := int64(math.Sqrt(float64(n)))
	one, three := make([]int64, root+1), make([]int64, root+1)
	high1, high3 := make([]int64, root+1), make([]int64, root+1)
	for i := int64(1); i <= root; i++ {
		one[i], three[i] = (i-1)/4, (i+1)/4
		high1[i], high3[i] = (n/i-1)/4, (n/i+1)/4
	}
	for p := int64(3); p <= root; p += 2 {
		a, b := one[p-1], three[p-1]
		if one[p] == a && three[p] == b {
			continue
		}
		flip := p%4 == 3
		for i := int64(1); i <= min(root, n/(p*p)); i++ {
			j := i * p
			var u, v int64
			if j <= root {
				u, v = high1[j]-a, high3[j]-b
			} else {
				u, v = one[n/j]-a, three[n/j]-b
			}
			if flip {
				u, v = v, u
			}
			high1[i] -= u
			high3[i] -= v
		}
		for i := root; i >= p*p; i-- {
			u, v := one[i/p]-a, three[i/p]-b
			if flip {
				u, v = v, u
			}
			one[i] -= u
			three[i] -= v
		}
	}

	parity := make([]int64, root+1)
	var total int64
	for p := int64(5); p <= root; p += 4 {
		if one[p] == one[p-1] {
			continue
		}
		for power := p; power <= root; power *= p {
			for j := power; j <= root; j += power {
				parity[j] ^= 1
			}
		}
		sign := int64(-1)
		for power := p * p * p; power <= n; power *= p * p {
			for scale := int64(1); scale <= 2; scale++ {
				total += sign * int64(math.Sqrt(float64(n/(scale*power))))
			}
			sign = -sign
			if power > n/(p*p) {
				break
			}
		}
	}
	for scale := int64(1); scale <= 2; scale++ {
		for m := int64(1); scale*m*m <= n; m++ {
			j := scale * m * m
			total += parity[m]
			if j <= root {
				total += high1[j]
			} else {
				total += one[n/j]
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(1000000000000)) }
