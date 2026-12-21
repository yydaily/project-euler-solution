package main

import (
	"fmt"
)

func solve(n int) int {
	size := n * n
	cost := make([]byte, size/2+1)
	for i := range cost {
		cost[i] = 4
	}
	mark := func(k int) { cost[min(k, size-k)] = 3 }
	for a := 1; a <= n; a++ {
		for b := a; b <= n; b++ {
			mark(a * b)
		}
		for b := 1; b < n-a; b++ {
			c, ab := n-a-b, 2*a*b
			mark(a*a + b*b)
			mark(a*a + b*b + c*c)
			mark(a*b + b*c + c*a)
			mark(ab)
			mark(a*a + ab)
			mark(c*c + ab)
			mark(a*a + c*c + ab)
		}
	}
	for a := 1; a < n; a++ {
		cost[min(a*a, size-a*a)] = 2
		cost[2*a*(n-a)] = 2
	}
	cost[0] = 1
	total := 0
	for _, v := range cost {
		total += 2 * int(v)
	}
	if size%2 == 0 {
		total -= int(cost[size/2])
	}
	return total
}
func main() { fmt.Println(solve(10000)) }
