package main

import (
	"fmt"
)

func turns(x, y int64) int64 {
	var a, b, c int64 = 0, 1, 2
	var elapsed int64
	for x != y {
		if x < y {
			x, y = y, x
			a, b = b, a
		}
		q := (x - 1) / y
		x -= q * y
		elapsed += 3 * (q / 2)
		if q%2 != 0 {
			elapsed += (c - a + 3) % 3
			a, c = c, a
		}
	}
	return elapsed + c + 1
}

func power(a, b int64) int64 {
	result := int64(1)
	for i := int64(0); i < b; i++ {
		result *= a
	}
	return result
}

func solve() int64 {
	var total int64
	for a := int64(1); a <= 7; a++ {
		for b := int64(1); b <= 19; b++ {
			total += turns(power(a, b), power(b, a))
		}
	}
	return total
}

func main() {
	fmt.Println(solve())
}
