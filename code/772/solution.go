package main

import (
	"fmt"
)

func solve(k int) int64 {
	composite := make([]bool, (k+1)/2)
	for p := 3; p*p <= k; p += 2 {
		if !composite[p/2] {
			for j := p * p; j <= k; j += 2 * p {
				composite[j/2] = true
			}
		}
	}
	total := int64(2)
	for total <= int64(k) {
		total *= 2
	}
	for p := 3; p <= k; p += 2 {
		if composite[p/2] {
			continue
		}
		power := int64(p)
		for power*int64(p) <= int64(k) {
			power *= int64(p)
		}
		total = total * power % 1000000007
	}
	return total
}
func main() { fmt.Println(solve(100000000)) }
