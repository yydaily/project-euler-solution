package main

import (
	"fmt"
)

func fixed(k int) int64 {
	// Sum d+1 over the divisors d of 2^k-1.
	n := int64(1)<<k - 1
	sigma, count := int64(1), int64(1)
	for p := int64(3); p*p <= n; p += 2 {
		if n%p != 0 {
			continue
		}
		series, terms := int64(1), int64(1)
		for n%p == 0 {
			n /= p
			series = series*p + 1
			terms++
		}
		sigma *= series
		count *= terms
	}
	if n > 1 {
		sigma *= n + 1
		count *= 2
	}
	return sigma + count
}
func exact(k int) int64 {
	answer := fixed(k)
	for j := 1; j < k; j++ {
		if k%j == 0 {
			answer -= exact(j)
		}
	}
	return answer
}
func main() { fmt.Println(exact(60)) }
