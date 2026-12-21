package main

import (
	"fmt"
	"math"
)

func squares(k int64) int64 { return k * (k + 1) * (2*k + 1) / 6 }

func solve(n int64) int64 {
	var ans int64
	if n >= 3 {
		ans = 6
	}
	for u := int64(0); u*(u+1) <= n; u++ {
		low := u
		if low < 2 {
			low = 2
		}
		for v := -u; v <= u; v++ {
			room := 2*n - u*(u+1) - v*(v+1)
			if room < low*(low+1) {
				continue
			}
			high := int64((math.Sqrt(float64(4*room+1)) - 1) / 2)
			part := squares(high) - squares(low-1) + (high-low+1)*(u*u+v*v)
			ans = (ans + 2*part) % 433494437
		}
	}
	return ans
}

func main() {
	fmt.Println(solve(100000000))
}
