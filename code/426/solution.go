package main

import "fmt"

func main() {
	const last, inf = 10000000, 1000000000
	stack := []int{inf}
	var s, sum int64 = 290797, 0
	for i := 0; i <= last+1; i++ {
		x := int(s%64) + 1
		if i > last {
			x = inf
		}
		s = s * s % 50515093
		for len(stack) >= 2 && stack[len(stack)-1] <= x {
			n := len(stack)
			left, y := stack[n-2], stack[n-1]
			stack = stack[:n-2]
			sum += int64(y) * int64(y)
			if left == inf || x == inf {
				x = inf
			} else {
				x += left - y
			}
		}
		stack = append(stack, x)
	}
	fmt.Println(sum)
}
