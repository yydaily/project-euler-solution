package main

import "fmt"

func choose(n, k int) int64 {
	if k < 0 || k > n {
		return 0
	}
	value := int64(1)
	for i := 1; i <= k; i++ {
		value = value * int64(n-i+1) / int64(i)
	}
	return value
}

func main() {
	const n = 70 / 5 // Crossings of each edge between headings.
	var total int64
	for j := 0; j <= n; j++ {
		// Orders of exits with the last turn fixed at a non-start heading.
		left, right := choose(n-1, j-1), choose(n-1, j)
		// Each cut of the five-cycle gives one possible last-exit tree.
		for k := 0; k <= 4; k++ {
			ways := choose(n, j)
			for i := 0; i < 4; i++ {
				if i < k {
					ways *= left
				} else {
					ways *= right
				}
			}
			total += ways
		}
	}
	fmt.Println(total)
}
