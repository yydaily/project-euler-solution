package main

import (
	"fmt"
)

func solve(a, b int) int64 {
	length := 2 * (a + b)
	initial := 0
	for d, copies := range []int{a, b, a, b} {
		for i := 0; i < copies; i++ {
			initial = 4*initial + d
		}
	}
	memo := make(map[int64]int64)
	var count func(int, int) int64
	count = func(word, blocked int) int64 {
		key := int64(word)<<length | int64(blocked)
		if saved, ok := memo[key]; ok {
			return saved
		}
		var total int64
		earlier := 0
		for i := 0; i+1 < length; i++ {
			pair := (word >> (2 * i)) & 15
			x, y := pair&3, pair>>2
			if x <= y {
				continue
			}
			bit := 1 << i
			if blocked&bit == 0 {
				delta := (x ^ y) << (2 * i)
				next := word ^ delta ^ (delta << 2)
				mask := (blocked | earlier) &^ (bit | (bit >> 1) | (bit << 1))
				total += count(next, mask)
			}
			earlier |= bit
			// A skipped zero cannot move right to unblock this position.
			if y == 0 {
				break
			}
		}
		if earlier == 0 {
			total = 1
		}
		memo[key] = total
		return total
	}
	return count(initial, 0)
}
func main() { fmt.Println(solve(4, 2)) }
