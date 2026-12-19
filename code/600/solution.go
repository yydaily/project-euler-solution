package main

import (
	"fmt"
)

func solve(n int) int64 {
	coeff := []int64{1}
	for _, step := range []int{1, 2, 3, 4, 6} {
		next := make([]int64, len(coeff)+12-step)
		for i, value := range coeff {
			for shift := 0; shift < 12; shift += step {
				next[i+shift] += value
			}
		}
		coeff = next
	}
	var total int64
	for i, c := range coeff {
		if i > n-6 || (n-6-i)%12 != 0 {
			continue
		}
		k := int64((n - 6 - i) / 12)
		ways := (k + 1) * (k + 2) * (k + 3) * (k + 4) / 24
		total += c * ways
	}
	return total
}
func main() { fmt.Println(solve(55106)) }
