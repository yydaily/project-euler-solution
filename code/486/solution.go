package main

import "fmt"

func solve(limit int64) int64 {
	const mod, blocks int64 = 87654321, 1216562
	const period = 6 * blocks
	const inverse = 75785356 // inverse of 200*blocks modulo mod
	base := []int64{84, 116, 148, 180, 214, 250}
	var power, total int64 = 128, 0
	for t := int64(0); t < blocks; t++ {
		for j, avoid := range base {
			n := 6 + 6*t + int64(j)
			if n > limit {
				return total
			}
			// Shift by whole periods to the first divisible value.
			shift := (power - 2 - avoid - 200*t) * inverse % mod
			if shift < 0 {
				shift += mod
			}
			first := n + period*shift
			if first <= limit {
				total += 1 + (limit-first)/(period*mod)
			}
			power = power * 2 % mod
		}
	}
	return total
}
func main() { fmt.Println(solve(1000000000000000000)) }
