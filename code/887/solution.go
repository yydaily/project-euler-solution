package main

import (
	"fmt"
)

func solve() int64 {
	n := int64(1)
	for i := 0; i < 10; i++ {
		n *= 7
	}
	total := n * (n - 1) / 2
	for d := 1; d <= 7; d++ {
		for k := 0; ; k++ {
			capacity := int64(1) << k
			if k > d {
				capacity -= (int64(1) << (k - d)) - 1 - int64(k-d)
			}
			if capacity >= n {
				break
			}
			total += n - capacity
		}
	}
	return total
}

func main() {
	fmt.Println(solve())
}
