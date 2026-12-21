package main

import (
	"fmt"
)

type run struct{ height, count int64 }

func solve(n int) int64 {
	var stack []run
	push := func(height, count int64) {
		if count == 0 {
			return
		}
		if len(stack) > 0 && stack[len(stack)-1].height == height {
			stack[len(stack)-1].count += count
		} else {
			stack = append(stack, run{height, count})
		}
	}
	seed := int64(290797)
	for i := 0; i < n; i++ {
		sum, size := seed, int64(1)
		for len(stack) > 0 && stack[len(stack)-1].height > sum/size {
			r := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			sum += r.height * r.count
			size += r.count
		}
		push(sum/size, size-sum%size)
		push(sum/size+1, sum%size)
		seed = seed * seed % 50515093
	}
	seed = 290797
	var surplus, moves int64
	for _, r := range stack {
		for i := int64(0); i < r.count; i++ {
			surplus += seed - r.height
			moves += surplus
			seed = seed * seed % 50515093
		}
	}
	return moves
}

func main() {
	fmt.Println(solve(10000000))
}
