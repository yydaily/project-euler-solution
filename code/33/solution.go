package main

import "fmt"

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	numerator, denominator := 1, 1

	// Cancelling c in (10a + c) / (10c + b) leaves a/b, with a < b < c.
	for a := 1; a <= 9; a++ {
		for b := a + 1; b <= 9; b++ {
			for c := b + 1; c <= 9; c++ {
				if (10*a+c)*b == (10*c+b)*a {
					numerator *= a
					denominator *= b
				}
			}
		}
	}

	fmt.Println(denominator / gcd(numerator, denominator))
}
