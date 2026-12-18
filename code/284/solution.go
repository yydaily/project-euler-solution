package main

import (
	"fmt"
	"strconv"
)

func solve(length int) string {
	digits := make([]int, length)
	digits[0] = 7
	carry := 49 / 14
	left, right, total := 7, 8, 16
	for i := 1; i < length; i++ {
		// The two terms containing the unknown digit sum to 14 * digit.
		sum := carry
		for j := 1; j < i; j++ {
			sum += digits[j] * digits[i-j]
		}
		digit := sum % 14
		other := 13 - digit
		digits[i] = digit
		carry = sum/14 + digit
		left += digit
		right += other
		if digit != 0 {
			total += left
		}
		if other != 0 {
			total += right
		}
	}
	return strconv.FormatInt(int64(total), 14)
}

func main() { fmt.Println(solve(10000)) }
