package main

import "fmt"

func push(stack []int64, current int64) []int64 {
	for len(stack) >= 2 {
		end := len(stack) - 1
		if stack[end-1] > stack[end] || stack[end] < current {
			break
		}
		current += stack[end-1] - stack[end]
		stack = stack[:end-1]
	}
	return append(stack, current)
}

func solve(n int) int64 {
	var stack, block []int64
	var total, value int64
	for start := 0; start < n; {
		// Double the checkpoint until a complete period fits in one block.
		end := start + min(n-start, max(1, start))
		checkpoint, subtotal := value, int64(0)
		block = block[:0]
		i := start
		for i < end {
			subtotal += value
			block = push(block, value)
			value = (value*value + 45) % 1000000007
			i++
			if value == checkpoint {
				break
			}
		}
		length, copies := i-start, 1
		if value == checkpoint {
			copies = (n - start) / length
		}
		total += int64(copies) * subtotal
		for j := 0; j < copies; j++ {
			for _, x := range block {
				stack = push(stack, x)
			}
		}
		start += copies * length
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
