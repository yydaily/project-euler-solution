package main

import "fmt"

func count(factors []int64, m int64) int64 {
	if len(factors) == 0 {
		// Here 3 does not divide the coordinate sum. Count 0 < x < m with x = -m mod 3.
		return (m + 1) / 3
	}
	return count(factors[1:], m) - count(factors[1:], m/factors[0])
}

func main() {
	const sum int64 = (12017639147 + 3) / 2
	remaining := sum
	var factors []int64
	for p := int64(2); p*p <= remaining; p++ {
		if remaining%p == 0 {
			factors = append(factors, p)
			for remaining%p == 0 {
				remaining /= p
			}
		}
	}
	if remaining > 1 {
		factors = append(factors, remaining)
	}
	fmt.Println(count(factors, sum))
}
