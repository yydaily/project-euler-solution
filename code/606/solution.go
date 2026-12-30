package main

import (
	"fmt"
	"math"
)

const mod = 1000000000

func initial(x int64) int64 {
	a, b := x, x+1
	if a%2 == 0 {
		a /= 2
	} else {
		b /= 2
	}
	triangle := (a % mod) * (b % mod) % mod
	return (triangle*triangle + mod - 1) % mod
}

func solve(limit int64) int64 {
	root := int64(math.Sqrt(float64(limit)))
	low, high := make([]int32, root+1), make([]int32, root+1)
	for i := int64(1); i <= root; i++ {
		low[i] = int32(initial(i))
		high[i] = int32(initial(limit / i))
	}
	// A high denominator can contain at most one already processed prime.
	active := make([]int32, 0, root)
	used := make([]bool, root+1)
	for i := int64(2); i <= root; i++ {
		active = append(active, int32(i))
	}
	for p := int64(2); p <= root; p++ {
		before := int64(low[p-1])
		if int64(low[p]) == before {
			continue
		}
		square, cube := p*p, p*p*p%mod
		keep, end := active[:0], limit/square
		for _, item := range active {
			i := int64(item)
			if i > end {
				break
			}
			if i%p == 0 {
				if used[i] || (i/p)%p == 0 {
					continue
				}
				used[i] = true
			}
			keep = append(keep, item)
			j := i * p
			var value int64
			if j <= root {
				value = int64(high[j])
			} else {
				value = int64(low[limit/j])
			}
			high[i] = int32((int64(high[i]) + mod - cube*(value-before)%mod) % mod)
		}
		active = keep
		for x := root; x >= square; x-- {
			low[x] = int32((int64(low[x]) + mod - cube*(int64(low[x/p])-before)%mod) % mod)
		}
	}
	var total int64
	for p := int64(2); p <= root; p++ {
		if low[p] != low[p-1] {
			total = (total + (p*p*p%mod)*int64(high[p]-low[p])) % mod
		}
	}
	return (total + mod) % mod
}
func main() { fmt.Printf("%09d\n", solve(1000000000000)) }
