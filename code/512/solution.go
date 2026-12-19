package main

import (
	"fmt"
)

var memo = map[int64]int64{}

func solve(n int64) int64 {
	if v, ok := memo[n]; ok {
		return v
	}
	odds := (n + 1) / 2
	total := odds * odds
	// Remove odd multipliers greater than one, grouped by floor(n/d).
	for d := int64(3); d <= n; {
		q := n / d
		last := n / q
		count := (last-d)/2 + 1
		total -= count * solve(q)
		d += 2 * count
	}
	memo[n] = total
	return total
}
func main() { fmt.Println(solve(500000000)) }
