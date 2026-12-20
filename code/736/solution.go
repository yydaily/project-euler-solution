package main

import (
	"fmt"
)

func search(x, y int64, r, s int) int64 {
	if x == y {
		if r+s == 0 {
			return x
		}
		return 0
	}
	if ((x+int64(r))<<s) < (y<<r)+int64(s) || ((y+int64(s))<<r) < (x<<s)+int64(r) {
		return 0
	}
	if r > 0 {
		if result := search(x+1, 2*y, r-1, s); result != 0 {
			return result
		}
	}
	if s > 0 {
		return search(2*x, y+1, r, s-1)
	}
	return 0
}
func solve() int64 {
	for k := 46; k <= 55; k++ {
		if result := search(45, 90, k, k); result != 0 {
			return result
		}
	}
	return 0
}
func main() { fmt.Println(solve()) }
