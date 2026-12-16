package main

import "fmt"

func familySize(composite []bool, base, step int, leading bool) int {
	start := 0
	if leading {
		start = 1
	}
	count := 0
	for d := start; d <= 9; d++ {
		if !composite[base+d*step] {
			count++
		}
	}
	return count
}

func main() {
	// A six-digit family exists, so covering all numbers up to six digits suffices.
	const limit = 1_000_000
	composite := make([]bool, limit)
	for p := 2; p*p < limit; p++ {
		if !composite[p] {
			for m := p * p; m < limit; m += p {
				composite[m] = true
			}
		}
	}

	// Changing the units leaves at most four primes. Changing 1, 2, 4 or 5
	// positions gives at least three multiples of 3, so change exactly three.
	for p := 1001; p < limit; p += 2 {
		if composite[p] {
			continue
		}
		for high := 1000; high <= p; high *= 10 {
			digit := p / high % 10
			if digit > 2 { // The smallest member needs seven larger replacements.
				continue
			}
			for mid := 100; mid < high; mid *= 10 {
				if p/mid%10 != digit {
					continue
				}
				for low := 10; low < mid; low *= 10 {
					if p/low%10 != digit {
						continue
					}

					step := high + mid + low
					base := p - digit*step
					if familySize(composite, base, step, p < 10*high) == 8 {
						fmt.Println(p)
						return
					}
				}
			}
		}
	}
}
