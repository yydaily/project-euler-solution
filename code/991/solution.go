package main

import (
	"fmt"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
func solve(n int) int64 {
	var total int64
	for p := 1; p*p < 4*n; p++ {
		for q := p/4 + 1; q*q < n; q++ {
			sum := p * (5*q - p)
			if sum > n {
				break
			}
			if q*q >= sum || q*q <= sum-p*q {
				continue
			}
			if gcd(p, q) != 1 {
				continue
			}
			k := int64(n / sum)
			total += int64(sum) * k * (k + 1) / 2
		}
	}
	return total
}

func main() {
	fmt.Println(solve(10000000))
}
