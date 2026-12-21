package main

import (
	"fmt"
)

func solve(a, b int) int64 {
	counts, sums := make([]int64, a+1), make([]int64, a+1)
	counts[a] = 1
	for i := 1; i < b; i++ {
		var count, total int64
		for j := a; j > 0; j-- {
			x := a*b - i*a - j*b
			oldCount, oldSum := counts[j], sums[j]
			if x > 0 {
				counts[j] += count
				sums[j] += total + count*int64(x)
			}
			count += oldCount
			total += oldSum
		}
	}
	var answer int64
	for _, v := range sums {
		answer += v
	}
	return answer
}

func main() {
	fmt.Println(solve(19, 53))
}
