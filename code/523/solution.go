package main

import (
	"fmt"
)

func expected(n int) float64 {
	total := 0.0
	for i := 2; i <= n; i++ {
		// Sum over the i equally likely ranks.
		sum := (int64(1) << (i - 1)) - 1
		total += float64(sum) / float64(i)
	}
	return total
}
func main() { fmt.Printf("%.2f\n", expected(30)) }
