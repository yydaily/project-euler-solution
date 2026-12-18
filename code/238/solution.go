package main

import (
	"fmt"
	"strconv"
)

func period() []byte {
	const seed = 14025256
	value := int64(seed)
	var digits []byte
	for {
		digits = strconv.AppendInt(digits, value, 10)
		value = value * value % 20300713
		if value == seed {
			return digits
		}
	}
}

func solve(limit int64) int64 {
	digits := period()
	size := 0
	for _, c := range digits {
		size += int(c - '0')
	}

	// Mark prefix sums modulo the digit sum of one period.
	endpoint := make([]bool, size)
	sum := 0
	for _, c := range digits {
		endpoint[sum%size] = true
		sum += int(c - '0')
	}

	full, tail := limit/int64(size), int(limit%int64(size))
	var total int64
	for k := 1; k <= size; k++ {
		target := k % size
		for i, c := range digits {
			if endpoint[target] {
				count := full
				if k <= tail {
					count++
				}
				total += count * int64(i+1)
				break
			}
			target += int(c - '0')
			if target >= size {
				target -= size
			}
		}
	}
	return total
}

func main() { fmt.Println(solve(2_000_000_000_000_000)) }
