package main

import "fmt"

func noCarry(limit, n, base int64) int64 {
	count, ways := int64(0), int64(1)
	for limit > 0 {
		digit, choices := limit%base, base-n%base
		if digit < choices {
			count += digit * ways
		} else {
			count = choices * ways
		}
		ways *= choices
		limit /= base
		n /= base
	}
	return count
}

func residues(n, base int64, digits int) []int64 {
	values := []int64{0}
	place := int64(1)
	for i := 0; i < digits; i++ {
		size := len(values)
		for d := int64(1); d < base-n%base; d++ {
			for _, v := range values[:size] {
				values = append(values, v+d*place)
			}
		}
		n /= base
		place *= base
	}
	return values
}

func compatible(a, b int64) bool {
	for b > 0 {
		if a%5+b%5 >= 5 {
			return false
		}
		a /= 5
		b /= 5
	}
	return true
}

func solve(digits int, n int64) int64 {
	two, five := int64(1), int64(1)
	for i := 0; i < digits; i++ {
		two *= 2
		five *= 5
	}
	limit := two*five - n
	inv := int64(1)
	for inv*five%two != 1 {
		inv += 2
	}
	binary := residues(n, 2, digits)
	var both int64
	for _, a := range residues(n, 5, digits) {
		for _, b := range binary {
			// CRT gives exactly one candidate below 10^digits.
			t := (b - a%two + two) * inv % two
			x := a + five*t
			if x < limit && x&n == 0 && compatible(t, n/five) {
				both++
			}
		}
	}
	return limit - noCarry(limit, n, 2) - noCarry(limit, n, 5) + both
}

func main() { fmt.Println(solve(18, 1000000000000-10)) }
