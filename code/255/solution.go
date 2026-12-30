package main

import "fmt"

func steps(low, high, x int64) int64 {
	total := high - low + 1
	y := (x + (low+x-1)/x) / 2
	end := (2*y + 1 - x) * x
	for low <= high {
		last := min(high, end)
		if y != x {
			// Near convergence only y and y-1 can be fixed points.
			cut := y * (y - 1)
			if low > (y-1)*(y-2) {
				total += last - low + 1
				if low <= cut {
					total += min(last, cut) - low + 1
				}
			} else {
				total += steps(low, last, y)
			}
		}
		low = last + 1
		y++
		end += 2 * x
	}
	return total
}

func main() {
	const first = 10000000000000
	total := steps(first, 10*first-1, 7000000)
	fmt.Printf("%.10f\n", float64(total)/(9*first))
}
