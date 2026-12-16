package main

import "fmt"

func firstRun(target int) int {
	for limit := 1024; ; limit *= 2 {
		counts := make([]byte, limit)
		streak := 0
		for n := 2; n < limit; n++ {
			// Only primes are still unmarked. Count each prime once per multiple.
			if counts[n] == 0 {
				for multiple := n; multiple < limit; multiple += n {
					counts[multiple]++
				}
			}

			if int(counts[n]) == target {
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
