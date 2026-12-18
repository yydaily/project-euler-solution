package main

import "fmt"

func steps(low, high, x int64) int64 {
	total := high - low + 1
	for low <= high {
		y := (x + (low+x-1)/x) / 2
		last := min(high, (2*y+1-x)*x)
		if y != x {
			// The entire block may reach a fixed point on its next step.
			if y*(y-1) < low && last <= y*(y+1) {
				total += last - low + 1
			} else {
				total += steps(low, last, y)
			}
		}
		low = last + 1
	}
	return total
}

func main() {
	const first = 10000000000000
	total := steps(first, 10*first-1, 7000000)
	fmt.Printf("%.10f\n", float64(total)/(9*first))
}
