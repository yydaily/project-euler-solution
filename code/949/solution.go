package main

import (
	"fmt"
	"sort"
)

const mod int64 = 1001001011

type hist map[int]int64

func count(h hist, k int, exact bool) int64 {
	dist := hist{0: 1}
	for i := 0; i < k/2; i++ {
		next := hist{}
		for x, f := range h {
			for y, g := range dist {
				next[x+y] = (next[x+y] + f*g) % mod
			}
		}
		dist = next
	}
	keys := make([]int, 0, len(dist))
	for x := range dist {
		keys = append(keys, x)
	}
	sort.Ints(keys)
	freq, pref := make([]int64, len(keys)), make([]int64, len(keys)+1)
	for j, x := range keys {
		freq[j] = dist[x]
		pref[j+1] = (pref[j] + freq[j]) % mod
	}
	var total int64
	for z, f := range h {
		j := len(keys)
		var pairs int64
		for i, x := range keys {
			need := -z - x
			for j > 0 && keys[j-1] >= need {
				j--
			}
			ways := pref[j]
			if exact {
				ways = 0
				if j < len(keys) && keys[j] == need {
					ways = freq[j]
				}
			}
			pairs = (pairs + ways*freq[i]) % mod
		}
		total = (total + f*pairs) % mod
	}
	return total
}

func solve(n, k int) int64 {
	scale := 1 << n
	all, cold := hist{}, hist{}
	high := []int{scale, -scale}
	low := high
	for size := 2; size <= n; size++ {
		half := len(high)
		u, d := make([]int, 2*half), make([]int, 2*half)
		for w := range u {
			a, b := high[w%half], low[w/2]
			if a < b {
				step := scale
				for (a&-step)+step >= b {
					step /= 2
				}
				a = (a & -step) + step
				b = a
				if size == n {
					cold[a]++
				}
			}
			u[w], d[w] = a, b
			if size == n {
				all[a]++
			}
		}
		high, low = u, d
	}
	return (count(all, k, false) + count(cold, k, true)) % mod
}

func main() {
	fmt.Println(solve(20, 7))
}
