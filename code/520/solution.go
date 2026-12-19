package main

import (
	"fmt"
)

const mod int64 = 1000000123

// The first position excludes zero.
func visit(digit int, s, first, weight int64) int64 {
	if digit == 10 {
		power, series, total := s, int64(1), int64(0)
		for u := 1; u <= 39; u++ {
			series = series * (1 + power) % mod
			power = power * power % mod
			total += weight * first * series
		}
		return total % mod
	}
	delta := int64(1)
	if digit == 0 {
		delta = 0
	}
	result := visit(digit+1, s+1, first+delta, weight)
	if digit%2 == 0 {
		result += visit(digit+1, s-1, first-delta, weight)
	} else {
		result -= visit(digit+1, s-1, first-delta, weight)
		result += visit(digit+1, s, first, weight*2)
	}
	return result % mod
}
func solve() int64 {
	result := (visit(0, 0, 0, 1) + mod) % mod
	for i := 0; i < 10; i++ {
		result = (result + result%2*mod) / 2
	}
	return result
}
func main() { fmt.Println(solve()) }
