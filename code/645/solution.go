package main

import (
	"fmt"
)

func solve(days int) float64 {
	good, total := 1.0, 0.0
	for r := 1; r <= days; r++ {
		if 2*r > days {
			good = 0
		} else {
			good *= float64((days-2*r+2)*(days-2*r+1)) / float64((days-r+1)*(days-r))
		}
		total += (1 - good) * float64(days) / float64(r)
	}
	return total
}
func main() { fmt.Printf("%.4f\n", solve(10000)) }
