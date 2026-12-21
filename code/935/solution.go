package main

import (
	"fmt"
)

var cache = map[int64]int64{}

func oddMertens(n int64) int64 {
	if n == 0 {
		return 0
	}
	if value, ok := cache[n]; ok {
		return value
	}
	total := int64(1)
	for i := int64(3); i <= n; {
		q := n / i
		end := n / q
		total -= ((end+1)/2 - i/2) * oddMertens(q)
		i = end + 1
	}
	cache[n] = total
	return total
}

func count(limit, kind int64) int64 {
	var total int64
	for i := int64(1); i <= limit; {
		q := limit / i
		end := limit / q
		t := q
		if kind == 2 {
			t = (q + 1) / 2
		} else if kind == 4 {
			t = (q - 1) / 2
		}
		total += (oddMertens(end) - oddMertens(i-1)) * (t * t / 4)
		i = end + 1
	}
	return total
}

func solve(n int64) int64 {
	return count(n/4+1, 1) + count(n/2+1, 2) + count(n+1, 4)
}

func main() {
	fmt.Println(solve(100000000))
}
