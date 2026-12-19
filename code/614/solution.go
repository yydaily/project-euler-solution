package main

import (
	"fmt"
)

func solve(n int) int64 {
	const mod = 1000000007
	const block = 256
	values := make([]int32, n+1)
	for t := 0; t*(t+1)/2 <= n; t++ {
		values[t*(t+1)/2] = 1
	}
	var total int64
	for lo := 0; lo <= n; lo += block {
		hi := min(n+1, lo+block)
		var buf [block]int64
		for k := 8; 4*k*k < hi; k++ {
			shift := 4 * k * k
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
			for k := 1; k < 8 && 4*k*k <= i; k++ {
				if k%2 == 0 {
					acc -= int64(values[i-4*k*k])
				} else {
					acc += int64(values[i-4*k*k])
				}
			}
			value := (int64(values[i]) + 2*acc) % mod
			if value < 0 {
				value += mod
			}
			values[i] = int32(value)
			total += value
		}
	}
	return (total - 1) % mod
}
func main() { fmt.Println(solve(10000000)) }
