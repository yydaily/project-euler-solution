package main

import (
	"fmt"
)

func dies(c, d, k int) bool {
	s := c + d
	a := make([]int, s)
	a[s-1] = k
	for {
		for round := 0; round < 8; round++ {
			for i := 0; i < d; i++ {
				a[i] = (a[i] + a[i+c]) >> 1
			}
			for i := d; i < s; i++ {
				a[i] = (a[i] + a[i-d]) >> 1
			}
		}
		low, high := a[0], a[0]
		for _, v := range a {
			if v < low {
				low = v
			}
			if v > high {
				high = v
			}
		}
		if high == 0 {
			return true
		}
		if low > 0 {
			return false
		}
	}
}
func threshold(c, d int) int {
	low, high := 0, 1
	for dies(c, d, high) {
		low, high = high, 2*high
	}
	for high-low > 1 {
		mid := (low + high) / 2
		if dies(c, d, mid) {
			low = mid
		} else {
			high = mid
		}
	}
	return low
}
func divisor(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
func solve(limit int) int64 {
	table := make([]int, 3*limit/2+1)
	for i := 1; i < len(table); i++ {
		table[i] = threshold(1, i)
	}
	var total int64
	for c := 1; c <= limit; c++ {
		for d := 1; d <= limit; d++ {
			if divisor(c, d) != 1 {
				continue
			}
			// Compile the C++ version with -DCHECK_ALL to certify every pair.
			k := table[d+(c-1)/2]
			if d == 1 {
				k = threshold(c, 1)
			}
			largest := c
			if d > c {
				largest = d
			}
			total += int64(2*k+1) * int64(limit/largest)
		}
	}
	return total
}

func main() {
	fmt.Println(solve(160))
}
