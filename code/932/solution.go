package main

import (
	"fmt"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func inverse(a, b int64) int64 {
	if a == 1 {
		return 1
	}
	return (1 - b*inverse(b%a, a)) / a
}

func solve(digits int) int64 {
	var limit, total, base int64 = 1, 0, 1
	for i := 0; i < digits; i++ {
		limit *= 10
	}
	for d := 1; d <= (digits+1)/2; d++ {
		base *= 10
		m := base - 1
		for v := int64(1); v*v <= m; v++ {
			if m%v != 0 || gcd(v, m/v) != 1 {
				continue
			}
			for _, a := range []int64{v, m / v} {
				b := m / a
				x := m
				if b > 1 {
					x = a * ((inverse(a%b, b) + b) % b)
				}
				square := x * x
				if square >= base && square < limit && square%base >= base/10 {
					total += square
				}
			}
		}
	}
	return total
}

func main() {
	fmt.Println(solve(16))
}
