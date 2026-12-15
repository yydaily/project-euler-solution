package main

import "fmt"

func hasDistinctNonzeroDigits(n int) bool {
	var seen [10]bool
	for n > 0 {
		digit := n % 10
		if digit == 0 || seen[digit] {
			return false
		}
		seen[digit] = true
		n /= 10
	}
	return true
}

func main() {
	// To beat 918273645, x must start with 9. Five digits already make x and 2x too long.
	// Two- and three-digit values skip length 9 (8 -> 11 and 7 -> 11).
	// For four digits, 2x must start with 18 since 19 repeats 9, so x < 9500.
	// 90xx contains zero and 91xx repeats the 1 in 2x.
	for x := 9499; x >= 9200; x-- {
		candidate := x*100000 + 2*x
		if hasDistinctNonzeroDigits(candidate) {
			fmt.Println(candidate)
			break
		}
	}
}
