package main

import (
	"fmt"
)

func power(p, k int) int {
	base := p % 10007
	if base == 0 {
		return 0
	}
	value := 1
	for k %= 10006; k > 0; k >>= 1 {
		if k&1 != 0 {
			value = value * base % 10007
		}
		base = base * base % 10007
	}
	return value
}

func twiceSum(n, width int) int64 {
	limit := 18*n + 100
	composite := make([]bool, limit/2)
	for p := 3; p*p < limit; p += 2 {
		if !composite[p/2] {
			for j := p * p / 2; j < limit/2; j += p {
				composite[j] = true
			}
		}
	}
	prefix, window, freq := make([]int, n/10000+2), make([]int, width), make([]int, 20013)
	rank, median, below, p := (width-1)/2, 0, 0, 2
	var total int64
	for k := 1; k <= n; k++ {
		if k > 1 {
			if k == 2 {
				p = 3
			} else {
				p += 2
			}
			for p < limit && composite[p/2] {
				p += 2
			}
			if p >= limit {
				panic("prime bound")
			}
		}
		value := power(p, k)
		if k < len(prefix) {
			prefix[k] = value
		}
		value += prefix[k/10000+1]
		slot := (k - 1) % width
		if k > width {
			old := window[slot]
			freq[old]--
			if old < median {
				below--
			}
		}
		window[slot] = value
		freq[value]++
		if value < median {
			below++
		}
		if k < width {
			continue
		}
		for below > rank {
			median--
			below -= freq[median]
		}
		for below+freq[median] <= rank {
			below += freq[median]
			median++
		}
		upper := median
		if width%2 == 0 && below+freq[median] == rank+1 {
			upper++
			for freq[upper] == 0 {
				upper++
			}
		}
		total += int64(median + upper)
	}
	return total
}
func main() { fmt.Printf("%.1f\n", float64(twiceSum(10000000, 100000))/2) }
