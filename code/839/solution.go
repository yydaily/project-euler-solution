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
	seed, twice := int64(290797), int64(0)
	for i := 0; i < n; i++ {
		sum, size := seed, int64(1)
		for len(stack) > 0 && stack[len(stack)-1].height*size > sum {
			r := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			twice += r.count * (r.height*size - sum)
			sum += r.height * r.count
			size += r.count
		}
		q, rem := sum/size, sum%size
		twice += rem * (size - rem)
		push(q, size-rem)
		push(q+1, rem)
		seed = seed * seed % 50515093
	}
	return twice / 2
}

func main() {
	fmt.Println(solve(10000000))
}
