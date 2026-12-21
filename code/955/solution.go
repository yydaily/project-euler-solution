package main

import (
	"fmt"
)

func divisors(n int) []int {
	factors := []int{1}
	for p := 2; p*p <= n; p++ {
		if p > 2 && p%2 == 0 {
			continue
		}
		base, power := len(factors), 1
		for n%p == 0 {
			power *= p
			n /= p
			for _, x := range factors[:base] {
				factors = append(factors, x*power)
			}
		}
	}
	if n > 1 {
		for _, x := range factors {
			factors = append(factors, x*n)
		}
	}
	return factors
}

func solve(target int) int {
	k, index := 2, 0
	for step := 1; step < target; step++ {
		a, b := 1, 1
		other := divisors(k + 1)
		for _, x := range divisors(k) {
			for _, y := range other {
				if x > (k-1)/y || x*y <= a*b {
					continue
				}
				if x*y%2 == 1 || (k/x%2 == 1 && (k+1)/y%2 == 1) {
					a, b = x, y
				}
			}
		}
		d, quotient := a*b, (k/a)*((k+1)/b)
		k = (quotient + d - 1) / 2
		index += k - d
	}
	return index
}

func main() {
	fmt.Println(solve(70))
}
