package main

import "fmt"

func solve(n int) int64 {
	stack := make([]int64, 0, 64)
	var total, value int64
	for i := 0; i < n; i++ {
		total += value
		current := value
		value = (value*value + 45) % 1000000007
		for len(stack) >= 2 {
			end := len(stack) - 1
			if stack[end-1] > stack[end] || stack[end] < current {
				break
			}
			current += stack[end-1] - stack[end]
			stack = stack[:end-1]
		}
		stack = append(stack, current)
	}

	// The largest value in the remaining valley is always an end.
	left, right := 0, len(stack)-1
	var difference, sign int64 = 0, 1
	for left <= right {
		if stack[left] >= stack[right] {
			difference += sign * stack[left]
			left++
		} else {
			difference += sign * stack[right]
			right--
		}
		sign = -sign
	}
	return (total + difference) / 2
}
func main() { fmt.Println(solve(100000000)) }
