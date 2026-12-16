package main

import "fmt"

func digitCounts(n int) [10]int {
	var counts [10]int
	for n > 0 {
		counts[n%10]++
		n /= 10
	}
	return counts
}

func hasPermutedMultiples(x int) bool {
	counts := digitCounts(x)
	for k := 2; k <= 6; k++ {
		if digitCounts(k*x) != counts {
			return false
		}
	}
	return true
}

func main() {
	for lower := 1; ; lower *= 10 {
		// 6x must have as many digits as x.
		upper := (10*lower - 1) / 6
		// x and 2x agree modulo 9, so 9 divides x. Each power of 10 is 1 mod 9.
		for x := lower + 8; x <= upper; x += 9 {
			if hasPermutedMultiples(x) {
				fmt.Println(x)
				return
			}
		}
	}
}
