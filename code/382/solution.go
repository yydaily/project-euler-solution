package main

import "fmt"

const mod = 1_000_000_000

type poly [9]int64

// f(1)..f(9), and x^9 reduced modulo (x^6-2x^3-x^2+1)(x-1)^2(x-2).
var initial = poly{0, 0, 0, 2, 7, 19, 47, 108, 236}
var reduceX = poly{2, -5, 2, 0, 6, -7, 4, -5, 4}

func multiply(a, b poly) poly {
	var c [17]int64
	for i, x := range a {
		for j, y := range b {
			c[i+j] = (c[i+j] + x*y) % mod
		}
	}
	for i := 16; i >= 9; i-- {
		for j, v := range reduceX {
			c[i-9+j] = (c[i-9+j] + c[i]*v) % mod
		}
	}
	var result poly
	copy(result[:], c[:9])
	return result
}

func solve(n int64) int64 {
	result, power := poly{1}, poly{0, 1}
	for e := n - 1; e > 0; e /= 2 {
		if e%2 == 1 {
			result = multiply(result, power)
		}
		power = multiply(power, power)
	}
	var sum int64
	for i, x := range result {
		sum += x * initial[i]
	}
	return (sum%mod + mod) % mod
}

func main() { fmt.Printf("%09d\n", solve(1_000_000_000_000_000_000)) }
