package main

import (
	"fmt"
	"slices"
)

func main() {
	const n = 2000000
	keys := make([]int32, 0, n)
	var x, y, positive int64 = 1, 1, 0
	for i := 0; i < n; i++ {
		x = x * 1248 % 32323
		y = y * 8421 % 30103
		a, b := x-16161, y-15051
		if a == 0 && b == 0 {
			continue
		}
		// Normalize to [-1, 1] so the direction and sign fit in 32 bits.
		sign := int64(1)
		if a < 0 || (a == 0 && b < 0) {
			a, b, sign = -a, -b, 0
		}
		slope := b * 1_000_000_000 / (a + max(b, -b))
		keys = append(keys, int32(2*slope+sign))
		positive += sign
	}
	slices.Sort(keys)
	negative := int64(len(keys)) - positive
	var leftPos, leftNeg, total int64
	for i := 0; i < len(keys); {
		start := i
		slope, pos := keys[i]&^1, int64(0)
		for i < len(keys) && keys[i]&^1 == slope {
			pos += int64(keys[i] & 1)
			i++
		}
		neg := int64(i-start) - pos
		positive -= pos
		negative -= neg
		total += neg*leftPos*positive + pos*leftNeg*negative
		leftPos += pos
		leftNeg += neg
	}
	fmt.Println(total)
}
