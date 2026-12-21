package main

import (
	"fmt"
)

func steps(x, y int64) int64 {
	var count int64
	for y > 0 {
		count += x / y
		x, y = y, x%y
	}
	return count
}

func divisor(i, j, l int, cap int64) int64 {
	d := int64(1) << i
	for ; j > 0 && d <= cap; j-- {
		d *= 3
	}
	for ; l > 0 && d <= cap; l-- {
		d *= 5
	}
	return d
}

func solve() int64 {
	var a, b, sum int64 = 1, 1, 0
	for k := 1; k <= 18; k++ {
		a *= 6
		b *= 10
		for i := 0; i <= 2*k; i++ {
			for j := 0; j <= k; j++ {
				for l := 0; l <= k; l++ {
					d := divisor(i, j, l, b)
					if d > b {
						break
					}
					if d > divisor(2*k-i, k-j, k-l, b) {
						continue
					}
					t := steps(a, d)
					if u := steps(b, d); u < t {
						t = u
					}
					sum += t
					if d > a {
						sum += t - 1
					}
				}
			}
		}
	}
	return sum
}

func main() {
	fmt.Println(solve())
}
