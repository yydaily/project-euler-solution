package main

import (
	"fmt"
)

func solve(n int64) int64 {
	var total int64
	for i := int64(1); i*i < n; i++ {
		last := (n - 1) / i
		// Count (i,i) once and (i,j), (j,i) together for j > i.
		total += n - i*i + (last-i)*(2*n-i*(i+1+last))
	}
	return total
}
func main() { fmt.Println(solve(10_000_000)) }
