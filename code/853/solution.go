package main

import (
	"fmt"
)

func fib(n int) int64 {
	a, b := int64(0), int64(1)
	for i := 0; i < n; i++ {
		a, b = b, a+b
	}
	return a
}

// The only maximal proper divisors of 120 are 60, 40 and 24.
func contribution(d int64) int64 {
	if d >= 1000000000 || fib(30)%d == 0 || fib(20)%d == 0 || fib(12)%d == 0 {
		return 0
	}
	return d
}

func solve() int64 {
	target := fib(60)
	var total int64
	for d := int64(1); d*d <= target; d++ {
		if target%d != 0 {
			continue
		}
		total += contribution(d)
		if d*d != target {
			total += contribution(target / d)
		}
	}
	return total
}

func main() {
	fmt.Println(solve())
}
