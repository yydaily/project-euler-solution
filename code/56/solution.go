package main

import "fmt"

func main() {
	best := 0
	for a := 1; a < 100; a++ {
		if a%10 == 0 {
			continue // (10k)^b only appends zeros to k^b.
		}

		// Least significant digit first. Every power is below 100^99 = 10^198.
		digits := make([]int, 1, 198)
		digits[0] = 1
		for b := 1; b < 100; b++ {
			carry, sum := 0, 0
			for i, digit := range digits {
				product := digit*a + carry
				digits[i] = product % 10
				carry = product / 10
				sum += digits[i]
			}
			for carry > 0 {
				digits = append(digits, carry%10)
				sum += carry % 10
				carry /= 10
			}
			best = max(best, sum)
		}
	}
	fmt.Println(best)
}
