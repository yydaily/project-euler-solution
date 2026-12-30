package main

import (
	"fmt"
)

func solve(limit int64) int64 {
	const width = 2048
	start := []int64{0}
	slots := int64(0)
	for i := int64(1); i*(i+1)*i*(i+1) <= limit; i++ {
		start = append(start, i)
		slots += width/i + 1
	}
	size := int64(1)
	for size < 2*slots {
		size *= 2
	}
	table := make([]int64, size)
	var total int64
	for edge := int64(0); edge*edge < limit; edge += width {
		low := edge * edge
		high := min((edge+width)*(edge+width), limit)
		for i := int64(1); i < int64(len(start)); i++ {
			a := i * (i + 1)
			if a*a > high {
				break
			}
			j := start[i]
			for a*j*(j+1) <= high {
				value := a * j * (j + 1)
				k := ((value >> 2) ^ (value >> 19)) & (size - 1)
				// Entries from earlier intervals are empty in this interval.
				for table[k] > low && table[k] != value {
					k = (k + 1) & (size - 1)
				}
				if table[k] <= low {
					table[k] = value
					total++
				}
				j++
			}
			start[i] = j
		}
	}
	return total
}
func main() { fmt.Println(solve(100000000000000)) }
