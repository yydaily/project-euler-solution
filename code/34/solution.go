package main

import (
	"fmt"
	"slices"
	"strconv"
)

var powers = [...]int{1, 10, 100, 1000, 10000, 100000, 1000000, 10000000}
var factorial = [...]int{1, 1, 2, 6, 24, 120, 720, 5040, 40320, 362880}

func search(digits string, sum int) int {
	total := 0
	k := len(digits)
	if k >= 2 && powers[k-1] <= sum && sum < powers[k] {
		// Every permutation gives the same sum, so only that sum can match.
		candidate := []byte(strconv.Itoa(sum))
		slices.Sort(candidate)
		if string(candidate) == digits {
			total = sum
		}
	}

	// 8 * 9! < 10^7, and the smallest number grows tenfold per extra digit.
	if k == 7 {
		return total
	}

	first := byte('0')
	if len(digits) > 0 {
		first = digits[len(digits)-1]
	}
	for digit := first; digit <= '9'; digit++ {
		total += search(digits+string(digit), sum+factorial[digit-'0'])
	}
	return total
}

func main() {
	fmt.Println(search("", 0))
}
