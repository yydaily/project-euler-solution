package main

import (
	"fmt"
)

func solve(rank int64) int64 {
	const digits = 18
	const limit = 9 * digits
	var ways [digits + 1][limit + 1]int64
	for s := 2; s <= limit; s++ {
		ways[0][s] = 1
		for d := 2; d*d <= s; d++ {
			if s%d == 0 {
				ways[0][s] = 0
			}
		}
	}
	for r := 1; r <= digits; r++ {
		for s := 0; s+9*r <= limit; s++ {
			for d := 0; d < 10; d++ {
				ways[r][s] += ways[r-1][s+d]
			}
		}
	}
	if rank < 1 || rank > ways[digits][0] {
		return -1
	}
	sum := 0
	var value int64
	for r := digits - 1; r >= 0; r-- {
		for d := 0; d < 10; d++ {
			block := ways[r][sum+d]
			if rank > block {
				rank -= block
			} else {
				sum += d
				value = value*10 + int64(d)
				break
			}
		}
	}
	return value
}

func main() {
	fmt.Println(solve(10000000000000000))
}
