package main

import (
	"fmt"
)

func solve(n int64) int64 {
	var total int64
	for power := int64(2); power <= n+1; power *= 2 {
		total += n + 2 - power - (n+1)/power
	}
	return total
}
func main() { fmt.Println(solve(10000000000000000)) }
