package main

import (
	"fmt"
)

func squares(n int64) int64 { return n * (n + 1) * (2*n + 1) / 6 }
func solve(p, m int64) int64 {
	var total int64
	for lo := int64(1); lo <= p/2; {
		q := p / lo
		hi, count := p/q, q-1
		linear := (lo + hi) * (hi - lo + 1) / 2
		quadratic := squares(hi) - squares(lo-1)
		total += count * ((2*m+1)*linear - count*quadratic)
		lo = hi + 1
	}
	return total / 2
}
func main() { fmt.Println(solve(1000000, 1000000)) }
