package main

import "fmt"

func hasDistinctNonzeroDigits(a, b, product int) bool {
	var seen [10]bool
	for _, n := range []int{a, b, product} {
		for n > 0 {
			digit := n % 10
			if digit == 0 || seen[digit] {
				return false
			}
			seen[digit] = true
			n /= 10
		}
	}
	return true
}

func main() {
	products := make(map[int]bool)
	// A four-digit product leaves five digits for the factors: 1 + 4 or 2 + 3.
	for a := 2; a <= 99; a++ {
		if (a+1)%3 == 0 {
			continue
		}
		firstB := 100
		if a < 10 {
			firstB = 1000
		}
		// The digit sum is 45, so (a + 1)(b + 1) is 1 modulo 9.
		for (a+1)*(firstB+1)%9 != 1 {
			firstB++
		}
		for b := firstB; a*b <= 9999; b += 9 {
			product := a * b
			if hasDistinctNonzeroDigits(a, b, product) {
				products[product] = true
			}
		}
	}

	total := 0
	for product := range products {
		total += product
	}
	fmt.Println(total)
}
