package main

import (
	"fmt"
)

const mod int64 = 1000000123

// Only the sum of signs affects the geometric series.
func buildSeries() [21]int64 {
	var totals [21]int64
	for s := int64(-10); s <= 10; s++ {
		power, series := s, int64(1)
		for u := 1; u <= 39; u++ {
			series = series * (1 + power) % mod
			power = power * power % mod
			totals[s+10] += series
		}
	}
	return totals
}

var totals = buildSeries()

// The first position excludes zero.
func visit(digit int, s, first, weight int64) int64 {
	if digit == 10 {
		return weight * first * totals[s+10] % mod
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
