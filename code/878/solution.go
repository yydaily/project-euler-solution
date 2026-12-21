package main

import (
	"fmt"
)

func product(a, b int) int {
	value := 0
	for a != 0 {
		if a&1 != 0 {
			value ^= b
		}
		a >>= 1
		b <<= 1
	}
	return value
}

func extensions(a, b, n int64) int {
	count := 0
	for {
		next := a ^ (b << 1)
		if next > n {
			return count
		}
		count++
		a, b = b, next
	}
}

func solve(n int64, m int) int {
	side, count := 1, 0
	for side*side <= m {
		side *= 2
	}
	for b := 0; b < side && int64(b) <= n; b++ {
		for a := 0; a <= b; a++ {
			k := product(a^b, a^b) ^ (product(a, b) << 1)
			if k > m {
				continue
			}
			count++
			if b >= side/2 {
				count += extensions(int64(a), int64(b), n)
			}
			if a >= side/2 && a != b {
				count += extensions(int64(b), int64(a), n)
			}
		}
	}
	return count
}

func main() {
	fmt.Println(solve(100000000000000000, 1000000))
}
