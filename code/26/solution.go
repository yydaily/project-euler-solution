package main

import "fmt"

func cycleLength(d int) int {
	// Factors of 2 and 5 only affect the non-repeating prefix.
	for d%2 == 0 {
		d /= 2
	}
	for d%5 == 0 {
		d /= 5
	}
	if d == 1 {
		return 0
	}

	remainder, length := 10%d, 1
	for remainder != 1 {
		remainder = remainder * 10 % d
		length++
	}
	return length
}

func main() {
	bestDenominator, longest := 2, 0
	for d := 999; d >= 2; d-- {
		// There are at most d - 1 nonzero remainders.
		if d <= longest {
			break
		}
		length := cycleLength(d)
		if length >= longest {
			bestDenominator, longest = d, length
		}
	}
	fmt.Println(bestDenominator)
}
