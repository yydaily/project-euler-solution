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
	if a == 0 && b == 0 {
		return 0
	}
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
	if m == 0 {
		return 1
	}
	levels := 0
	for x := n; x >= int64(side); x >>= 1 {
		levels++
	}
	first, second := make([]int64, side), make([]int64, side)
	squares, products := make([]int, side), make([]int, side)
	for i := 0; i < side; i++ {
		squares[i] = product(i, i)
		x, y := int64(0), int64(i)
		for step := 0; step < levels; step++ {
			x, y = y, x^(y<<1)
		}
		first[i], second[i] = x, y
	}
	for b := 0; b < side && int64(b) <= n; b++ {
		for a := 0; a <= b; a++ {
			products[a] = products[a>>1] << 1
			if a&1 != 0 {
				products[a] ^= b
			}
			k := squares[a^b] ^ (products[a] << 1)
			if k > m {
				continue
			}
			count++
			if levels > 0 && b >= side/2 {
				count += levels - 1
				if first[a]^second[b] <= n {
					count++
				}
			}
			if levels > 0 && a >= side/2 && a != b {
				count += levels - 1
				if first[b]^second[a] <= n {
					count++
				}
			}
		}
	}
	return count
}

func main() {
	fmt.Println(solve(100000000000000000, 1000000))
}
