package main

import (
	"fmt"
)

const mod int64 = 1000000009

type digits [10]int64

func combine(a, b digits) (c digits) {
	for i, x := range a {
		for j, y := range b {
			k := i * j % 10
			c[k] = (c[k] + x*y) % mod
		}
	}
	return
}
func solve(r int, m int64) int64 {
	var total int64
	for place := int64(1); place <= m; place *= 10 {
		full, rest := (m+1)/(10*place), (m+1)%(10*place)
		var freq digits
		for d := range freq {
			freq[d] = full*place + min(place, max(0, rest-int64(d)*place))
		}
		dist := digits{1: 1}
		for e := r; e > 0; e /= 2 {
			if e%2 == 1 {
				dist = combine(dist, freq)
			}
			freq = combine(freq, freq)
		}
		for d, v := range dist {
			total = (total + place*int64(d)*v) % mod
		}
	}
	return total
}
func main() { fmt.Println(solve(234567, 765432)) }
