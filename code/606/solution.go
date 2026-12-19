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
	low, high := make([]int64, root+1), make([]int64, root+1)
	for i := int64(1); i <= root; i++ {
		low[i] = initial(i)
		high[i] = initial(limit / i)
	}
	for p := int64(2); p <= root; p++ {
		before := low[p-1]
		if low[p] == before {
			continue
		}
		square, cube := p*p, p*p*p%mod
		for i := int64(1); i <= min(root, limit/square); i++ {
			j := i * p
			var value int64
			if j <= root {
				value = high[j]
			} else {
				value = low[limit/j]
			}
			high[i] = (high[i] + mod - cube*(value-before)%mod) % mod
		}
		for x := root; x >= square; x-- {
			low[x] = (low[x] + mod - cube*(low[x/p]-before)%mod) % mod
		}
	}
	var total int64
	for p := int64(2); p <= root; p++ {
		if low[p] != low[p-1] {
			total = (total + (p*p*p%mod)*(high[p]-low[p])) % mod
		}
	}
	return (total + mod) % mod
}
func main() { fmt.Printf("%09d\n", solve(1000000000000)) }
