package main

import "fmt"

func triangular(n int) int {
	return n * (n + 1) / 2
}

func main() {
	const target = 2_000_000
	area, best := 0, target
	for width := 1; ; width++ {
		factor := triangular(width)
		if factor*factor >= target+best {
			break
		}
		// Find the first height whose rectangle count reaches the target.
		low, high := width, width
		for factor*triangular(high) < target {
			high *= 2
		}
		for low < high {
			mid := (low + high) / 2
			if factor*triangular(mid) < target {
				low = mid + 1
			} else {
				high = mid
			}
		}
		for height := max(width, low-1); height <= low; height++ {
			diff := factor*triangular(height) - target
			err := max(diff, -diff)
			if err < best {
				area, best = width*height, err
			}
		}
	}
	fmt.Println(area)
}
