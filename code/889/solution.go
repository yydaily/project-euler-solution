package main

import (
	"fmt"
)

const mod int64 = 1000062031

func power(e int64) int64 {
	var a, result int64 = 2, 1
	for e > 0 {
		if e%2 == 1 {
			result = result * a % mod
		}
		a = a * a % mod
		e /= 2
	}
	return result
}

func solve() int64 {
	const k, t int64 = 1000000000000000031, 100000000000031
	const r = 62
	row := [r + 1]int64{1}
	for i := 1; i <= r; i++ {
		for j := i; j >= 1; j-- {
			row[j] += row[j-1]
		}
	}
	var number, sum, higher int64
	for j := r; j >= 0; j-- {
		for b := 62; b >= 0; b-- {
			if (row[j]>>b)&1 == 0 {
				continue
			}
			i := int64(j)*t + int64(b)
			bit := power(i)
			number = (number + bit) % mod
			sum = (sum + (k-i-2*higher)%mod*bit) % mod
			higher++
		}
	}
	correction := (2*higher - k - 2) % mod
	return ((power(k)+1)*sum%mod + number*correction%mod + mod) % mod
}

func main() {
	fmt.Println(solve())
}
