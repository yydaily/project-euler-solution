package main

import "fmt"

var divisors = [...]int{2, 3, 5, 7, 11, 13, 17}

func search(digits *[10]int, pos, used int) int64 {
	if pos < 0 {
		var number int64
		for _, digit := range digits {
			number = number*10 + int64(digit)
		}
		return number
	}

	var total int64
	for digit := 0; digit <= 9; digit++ {
		bit := 1 << digit
		if used&bit != 0 || (pos == 0 && digit == 0) {
			continue
		}

		// Fill right to left, checking each new triple starting with the divisor 17.
		if pos >= 1 && pos <= 7 {
			triple := 100*digit + 10*digits[pos+1] + digits[pos+2]
			if triple%divisors[pos-1] != 0 {
				continue
			}
		}
		digits[pos] = digit
		total += search(digits, pos-1, used|bit)
	}
	return total
}

func main() {
	var digits [10]int
	fmt.Println(search(&digits, 9, 0))
}
