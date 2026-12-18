package main

import "fmt"

func main() {
	seen := make([]bool, 64)
	var answer int64 = 1
	for start := 0; start < 64; start++ {
		if seen[start] {
			continue
		}
		state := start
		length := 0
		for !seen[state] {
			seen[state] = true
			bit := ((state >> 5) ^ ((state >> 4) & (state >> 3))) & 1
			state = ((state << 1) & 63) | bit
			length += 1
		}
		// 长为 n 的环有 Lucas(n) 种不含相邻两个 1 的标记。
		var previous int64 = 2
		var current int64 = 1
		for i := 1; i < length; i++ {
			var next int64 = previous + current
			previous = current
			current = next
		}
		answer *= current
	}
	fmt.Println(answer)
}
