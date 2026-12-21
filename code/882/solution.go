package main

import (
	"fmt"
)

func solve(n int) int64 {
	unit := 1
	for unit <= n {
		unit *= 2
	}
	value := make([]int, n+1)
	var total int64
	for x := 1; x <= n; x++ {
		low, high := 0, 1<<31-1
		for bit := 1; bit <= x; bit *= 2 {
			y := x/(bit*2)*bit + x%bit
			if x&bit != 0 {
				if value[y] > low {
					low = value[y]
				}
			} else if value[y] < high {
				high = value[y]
			}
		}
		step := unit
		for (low/step+1)*step >= high {
			step /= 2
		}
		value[x] = (low/step + 1) * step
		total += int64(x) * int64(value[x])
	}
	return (total + int64(unit) - 1) / int64(unit)
}

func main() {
	fmt.Println(solve(100000))
}
