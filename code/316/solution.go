package main

import "fmt"

func expected(n int64) int64 {
	full, digits := int64(1), int64(0)
	for full <= n {
		full *= 10
		digits++
	}
	total := full - digits + 1
	for scale := int64(10); scale < full; scale *= 10 {
		if n/(full/scale) == n%scale {
			total += scale
		}
	}
	return total
}

func solve(top, end int64) int64 {
	var total int64
	for i := int64(2); i < end; i++ {
		total += expected(top / i)
	}
	return total
}

func main() { fmt.Println(solve(10000000000000000, 1000000)) }
