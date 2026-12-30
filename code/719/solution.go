package main

import (
	"fmt"
)

func possible(x, target int64) bool {
	if x <= target {
		return x == target
	}
	if x < 10*(target-9) {
		// Only a cut immediately after the leading digit can still work.
		place := int64(1)
		for 10*place <= x {
			place *= 10
		}
		return x/place+x%place == target
	}
	last := int64(-1)
	for scale := int64(10); scale <= x; scale *= 10 {
		prefix, suffix := x/scale, x%scale
		if suffix > target {
			break
		}
		if suffix != last && prefix+suffix >= target && possible(prefix, target-suffix) {
			return true
		}
		last = suffix
	}
	return false
}
func solve(limit int64) int64 {
	var total int64
	for start := int64(9); start <= limit; start += 9 {
		for root := start; root <= start+1 && root <= limit; root++ {
			if possible(root*root, root) {
				total += root * root
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(1_000_000)) }
