package main

import (
	"fmt"
	"math"
)

func solve(m int64) int64 {
	const mod = 1000000007
	total := m * (m - 1) % mod * (m - 2) % mod * 166666668 % mod
	total += 3 * (m - 1) * (m - 2)
	for i := int64(1); 4*i*i <= m; i++ {
		for j := i; j <= m/(4*i); j++ {
			square := 4 * i * (i + 1) * j * (j + 1)
			root := int64(math.Sqrt(float64(square)))
			if root*root > square {
				root--
			}
			left := m - (2*i*j + i + j + 1) - root
			if left < 0 {
				break
			}
			ways := 2 * left
			if root*root == square {
				ways++
			}
			if i == j {
				total += 3 * ways
			} else {
				total += 6 * ways
			}
		}
	}
	return total % mod
}
func main() { fmt.Println(solve(100_000_000)) }
