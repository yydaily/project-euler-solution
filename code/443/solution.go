package main

import "fmt"

// x is odd and at least 17.
func smallestFactor(x int64) int64 {
	if x%3 == 0 {
		return 3
	}
	for p := int64(5); p*p <= x; p += 6 {
		if x%p == 0 {
			return p
		}
		if x%(p+2) == 0 {
			return p + 2
		}
	}
	return x
}

func solve(limit int64) int64 {
	if limit < 6 {
		return limit + 9
	}
	if limit < 9 {
		return limit + 10
	}
	n := int64(9)
	for n < limit {
		step := (smallestFactor(2*n-1) - 1) / 2
		if n+step > limit {
			break
		}
		n += step
	}
	return limit + 2*n
}

func main() { fmt.Println(solve(1000000000000000)) }
