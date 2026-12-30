package main

import (
	"fmt"
	"math"
)

const mod int64 = 1000000000

func solve(n int64) int64 {
	root := int64(math.Sqrt(float64(n)))
	count, sums := make([]int64, 2*root+1), make([]int64, 2*root+1)
	for i := int64(1); i <= 2*root; i++ {
		x := i
		if i > root {
			x = n / (i - root)
		}
		count[i] = x - 1
		y := x % (2 * mod)
		sums[i] = (y*(y+1)/2 - 1) % mod
	}
	active := make([]int64, root)
	for i := range active {
		active[i] = int64(i + 1)
	}
	var total int64
	for p := int64(2); p <= root; p++ {
		if count[p] == count[p-1] {
			continue
		}
		before, end := count[root+1], n/(p*p)
		// Later queries only use denominators free of primes <= p.
		keep := active[:0]
		for _, i := range active {
			if i > end {
				break
			}
			if i%p == 0 {
				continue
			}
			keep = append(keep, i)
			d := i * p
			j := root + d
			if d > root {
				j = n / d
			}
			count[root+i] -= count[j] - count[p-1]
			sums[root+i] = (sums[root+i] - p*(sums[j]-sums[p-1])) % mod
		}
		active = keep
		// Numbers removed at this step have least prime factor p.
		total += p * (before - count[root+1])
		for i := root; i >= p*p; i-- {
			count[i] -= count[i/p] - count[p-1]
			sums[i] = (sums[i] - p*(sums[i/p]-sums[p-1])) % mod
		}
	}
	return (total + sums[root+1] + mod) % mod
}
func main() { fmt.Println(solve(1000000000000)) }
