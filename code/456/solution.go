package main

import (
	"fmt"
	"sort"
)

func main() {
	const n = 2000000
	keys := make([]int64, 0, n)
	var x, y, positive int64 = 1, 1, 0
	for i := 0; i < n; i++ {
		x = x * 1248 % 32323
		y = y * 8421 % 30103
		a, b := x-16161, y-15051
		if a == 0 && b == 0 {
			continue
		}
		var sign int64
		if a > 0 || (a == 0 && b > 0) {
			sign = 1
		}
		slope := int64(1 << 46)
		if a != 0 {
			slope = b * (1 << 30) / a
		}
		keys = append(keys, 2*(slope+(1<<46))+sign)
		positive += sign
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	negative := int64(len(keys)) - positive
	var leftPos, leftNeg, total int64
	for i := 0; i < len(keys); {
		start := i
		slope, pos := keys[i]/2, int64(0)
		for i < len(keys) && keys[i]/2 == slope {
			pos += keys[i] & 1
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
