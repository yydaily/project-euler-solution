package main

import "fmt"

func smallest(sum int64) int64 {
	v := sum % 9
	for j := int64(0); j < sum/9; j++ {
		v = 10*v + 9
	}
	return v
}

// Move one unit to the left, then minimize the suffix.
func nextSum(y int64) int64 {
	return advance(y, 0)
}

func advance(y, skipTo int64) int64 {
	place, suffix := int64(1), int64(0)
	// Skip a whole decimal block only if it ends before skipTo.
	for suffix == 0 || y%10 == 9 || (y/10+1)*(10*place) <= skipTo {
		suffix += y % 10
		place *= 10
		y /= 10
	}
	return (y+1)*place + smallest(suffix-1)
}

func better(a, b [10]int64) bool {
	if a[0] != b[0] {
		return a[0] < b[0]
	}
	for i := 1; i <= 9; i++ {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

func sg(sum int64) int64 {
	y := smallest(sum)
	best := [10]int64{y/362880 + 37}
	for y <= best[0]*362880 {
		var counts [10]int64
		rest, fact, skipTo := y, int64(362880), int64(0)
		for i := int64(9); i > 0; i-- {
			counts[i] = rest / fact
			counts[0] += counts[i] // Total length.
			rest %= fact
			if counts[0] > best[0] || (counts[0] == best[0] && rest != 0) {
				// Higher counts cannot change before the next (i+1)! multiple.
				block := fact * (i + 1)
				skipTo = (y/block + 1) * block
				break
			}
			fact /= i
		}
		if skipTo != 0 {
			y = advance(y, skipTo)
			continue
		}
		if better(counts, best) {
			best = counts
		}
		y = nextSum(y)
	}
	var result int64
	for i := int64(1); i <= 9; i++ {
		result += i * best[i]
	}
	return result
}

func main() {
	var total int64
	for i := int64(1); i <= 150; i++ {
		total += sg(i)
	}
	fmt.Println(total)
}
