package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod = 1000000007
	const block = 256
	limit := n / 4
	values := make([]int32, limit+1)
	for lo := 0; lo <= limit; lo += block {
		hi := min(limit+1, lo+block)
		var buf [block]int64
		for k := 16; k*k < hi; k++ {
			shift := k * k
			sign := int32(1)
			if k%2 == 0 {
				sign = -1
			}
			for j := max(0, shift-lo); j < hi-lo; j++ {
				buf[j] += int64(sign * values[lo+j-shift])
			}
		}
		for i := lo; i < hi; i++ {
			acc := buf[i-lo]
			for k := 1; k < 16 && k*k <= i; k++ {
				if k%2 == 0 {
					acc -= int64(values[i-k*k])
				} else {
					acc += int64(values[i-k*k])
				}
			}
			value := (1 + 2*acc) % mod
			if value < 0 {
				value += mod
			}
			values[i] = int32(value)
		}
	}
	// Each triangular number shifts the prefix series by its own degree.
	total := int64(mod - 1)
	for t := 0; t*(t+1)/2 <= n; t++ {
		total += int64(values[(n-t*(t+1)/2)/4])
	}
	return total % mod
}
func main() { fmt.Println(solve(10000000)) }
