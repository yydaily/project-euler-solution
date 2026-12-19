package main

import (
	"fmt"
)

const mod int64 = 1000000007

func power(x int64, k int) int64 {
	result := int64(1)
	x = (x + mod) % mod
	for ; k > 0; k >>= 1 {
		if k&1 != 0 {
			result = result * x % mod
		}
		x = x * x % mod
	}
	return result
}
func solve(n, k int) int64 {
	sg := make([]int32, n/2)
	index := 1
	for p := 3; p < n; p += 2 {
		if sg[p/2] != 0 {
			continue
		}
		index++
		for i := p / 2; i < n/2; i += p {
			if sg[i] == 0 {
				sg[i] = int32(index)
			}
		}
	}
	size := 1
	for size <= index {
		size *= 2
	}
	counts := make([]int64, size)
	counts[0] = int64((n - 1) / 2)
	sg[0] = 1
	for _, g := range sg {
		counts[g]++
	}
	// Only the mean of transformed powers is needed.
	for step := 1; step < size; step *= 2 {
		for i := 0; i < size; i += 2 * step {
			for j := i; j < i+step; j++ {
				x, y := counts[j], counts[j+step]
				counts[j], counts[j+step] = x+y, x-y
			}
		}
	}
	var total int64
	for _, x := range counts {
		total += power(x, k)
	}
	return total % mod * power(int64(size), int(mod)-2) % mod
}
func main() { fmt.Println(solve(10000000, 10000000)) }
