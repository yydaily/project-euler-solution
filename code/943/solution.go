package main

import (
	"fmt"
)

type block struct{ length, sum, state int64 }

func prefix(a, b int, n int64) int64 {
	depth, cap := 0, 0
	for int64(1)<<depth < n {
		depth++
	}
	for x := n; x >= int64(a+b); x /= int64(a + b) {
		cap++
	}
	cache := make([]block, 4<<cap)
	var state, total int64
	left := n
	var emit func(int, int)
	emit = func(depth, symbol int) {
		count := a
		if symbol != 0 {
			count = b
		}
		if depth == 0 {
			left--
			total += int64(count)
			return
		}
		flag := int64(1) << (depth - 1)
		mask := 2*flag - 1
		key := 4*flag + 2*(state&mask) + int64(symbol)
		if key < int64(len(cache)) {
			v := cache[key]
			if v.length > 0 && v.length <= left {
				left -= v.length
				total += v.sum
				state = (state &^ mask) | v.state
				return
			}
		}
		before, old := left, total
		child := 0
		if state&flag != 0 {
			child = 1
		}
		start := state
		for done := 1; done <= count; done++ {
			emit(depth-1, child)
			if left == 0 {
				return
			}
			if state == start && done < count {
				length := before - left
				copies := int64(count / done)
				if copies > before/length {
					copies = before / length
				}
				done *= int(copies)
				left = before - length*copies
				total = old + (total-old)*copies
				if left == 0 {
					return
				}
			}
		}
		state ^= flag
		if key < int64(len(cache)) {
			cache[key] = block{before - left, total - old, state & mask}
		}
	}
	emit(depth, 0)
	return total
}

func solve(limit int, n int64) int64 {
	var answer int64
	for a := 2; a <= limit; a++ {
		for b := 2; b <= limit; b++ {
			if a != b {
				answer = (answer + prefix(a, b, n)) % 2233222333
			}
		}
	}
	return answer
}

func main() {
	fmt.Println(solve(223, 22332223332233))
}
