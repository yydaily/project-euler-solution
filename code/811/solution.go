package main

import (
	"fmt"
)

const mod int64 = 1000062031

func power(a, e int64) int64 {
	v := int64(1)
	for e > 0 {
		if e%2 == 1 {
			v = v * a % mod
		}
		a = a * a % mod
		e /= 2
	}
	return v
}

func solve(t int64, r int) int64 {
	// The binomial coefficients occupy disjoint blocks for t >= r.
	row := make([]int64, r+1)
	row[0] = 1
	for i := 1; i <= r; i++ {
		for j := i; j >= 1; j-- {
			row[j] += row[j-1]
		}
	}
	ans, factor, previous := int64(1), int64(1), int64(r)*t+1
	for j := r; j >= 0; j-- {
		for k := r; k >= 0; k-- {
			if (row[j]>>k)&1 == 0 {
				continue
			}
			pos := int64(j)*t + int64(k)
			if previous > pos+1 {
				ans = ans * power(factor, previous-pos-1) % mod
			}
			factor = (3 + 5*factor) % mod
			previous = pos
		}
	}
	return ans
}

func main() {
	fmt.Println(solve(100000000000031, 62))
}
