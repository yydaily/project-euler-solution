package main

import "fmt"

func largestPrimeFactor(n int64) int64 {
	largest := int64(2)
	for n%2 == 0 {
		n /= 2
	}

	for d := int64(3); d <= n/d; d += 2 {
		for n%d == 0 {
			largest = d
			n /= d
		}
	}
	// Any remaining factor greater than 1 must be prime.
	if n > 1 {
		return n
	}
	return largest
}

func main() {
	fmt.Println(largestPrimeFactor(600851475143))
}
