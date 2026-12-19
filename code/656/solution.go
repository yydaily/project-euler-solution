package main

import (
	"fmt"
)

const mod = 1000000000000000

func firstSum(n, count, root int64) int64 {
	m, d, a := int64(0), int64(1), root
	previous, current, total := int64(0), int64(1), int64(0)
	upper := true
	for count > 0 {
		m = d*a - m
		d = (n - m*m) / d
		a = (root + m) / d
		if upper {
			k := min(count, a)
			total = (total + k*previous + k*(k+1)/2*current) % mod
			count -= k
		}
		previous, current = current, (previous+a*current)%mod
		upper = !upper
	}
	return total
}
func solve() int64 {
	total, root := int64(0), int64(1)
	for n := int64(2); n <= 1000; n++ {
		if (root+1)*(root+1) == n {
			root++
		} else {
			total = (total + firstSum(n, 100, root)) % mod
		}
	}
	return total
}
func main() { fmt.Printf("%015d\n", solve()) }
