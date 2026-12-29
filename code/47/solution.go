package main

import "fmt"

func firstRun(target int) int {
	counts := make([]byte, 2)
	streak := 0
	for low := 2; ; low *= 2 {
		high := 2 * low
		counts = append(counts, make([]byte, low)...)
		// Every proper prime divisor in [low, high) is smaller than low.
		for p := 2; p < low; p++ {
			if counts[p] != 0 {
				continue
			}
			first := (low + p - 1) / p * p
			for m := first; m < high; m += p {
				counts[m]++
			}
		}
		for n := low; n < high; n++ {
			factors := int(counts[n])
			if factors == 0 {
				factors = 1 // Keep primes marked by zero.
			}
			if factors == target {
				streak++
			} else {
				streak = 0
			}
			if streak == target {
				return n - target + 1
			}
		}
	}
}

func main() {
	fmt.Println(firstRun(4))
}
