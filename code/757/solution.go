package main

import (
	"fmt"
	"slices"
)

func solve(limit int64) int64 {
	start := []int64{0}
	var values []int64
	var total, edge int64
	for edge*edge < limit {
		edge += 100000
		high := min(edge*edge, limit)
		values = values[:0]
		for i := int64(1); ; i++ {
			a := i * (i + 1)
			if a*a > high {
				break
			}
			if i == int64(len(start)) {
				start = append(start, i)
			}
			j := start[i]
			for a*j*(j+1) <= high {
				values = append(values, a*j*(j+1))
				j++
			}
			start[i] = j
		}
		slices.Sort(values)
		for k, v := range values {
			if k == 0 || values[k-1] != v {
				total++
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(100000000000000)) }
