package main

import (
	"fmt"
	"slices"
)

func digitSum(n int64) int64 {
	var sum int64
	for n > 0 {
		sum += n % 10
		n /= 10
	}
	return sum
}

func main() {
	const limit = 999_999_999_999_999_999
	const rank = 30
	var terms []int64
	for base := int64(2); base <= 9*18; base++ {
		power := base
		for power <= limit/base {
			power *= base
			if power >= 10 && digitSum(power) == base {
				terms = append(terms, power)
			}
		}
	}
	// All omitted values exceed the limit, so the first 30 terms are final.
	if len(terms) < rank {
		panic("insufficient search range")
	}
	slices.Sort(terms)
	fmt.Println(terms[rank-1])
}
