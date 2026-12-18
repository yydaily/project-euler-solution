package main

import "fmt"

// hits counts the target digit in the common prefix of this block.
func search(digit int, start, size int64, places, hits int, before int64) int64 {
	if size == 1 {
		if before+int64(hits) == start {
			return start
		}
		return 0
	}
	width := size / 10
	suffixHits := int64(places-1) * (width / 10)
	var total int64
	for next := 0; next < 10; next++ {
		count := hits
		if next == digit {
			count++
		}
		after := before + int64(count)*width + suffixHits
		// The cumulative count is nondecreasing throughout the block.
		if before < start+width && after >= start {
			total += search(digit, start, width, places-1, count, before)
		}
		start += width
		before = after
	}
	return total
}

func main() {
	var total int64
	for d := 1; d <= 9; d++ {
		total += search(d, 0, 100000000000, 11, 0, 0)
	}
	fmt.Println(total)
}
