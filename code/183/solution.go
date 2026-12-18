package main

import (
	"fmt"
	"math"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func contribution(n int) int {
	k := int(float64(n) / math.E)
	// Compare P(k+1) / P(k) with 1 using logarithms.
	if math.Log(float64(n)/float64(k+1)) > float64(k)*math.Log1p(1/float64(k)) {
		k++
	}

	denominator := k / gcd(n, k)
	for _, p := range []int{2, 5} {
		for denominator%p == 0 {
			denominator /= p
		}
	}
	if denominator == 1 {
		return -n
	}
	return n
}

func main() {
	total := 0
	for n := 5; n <= 10000; n++ {
		total += contribution(n)
	}
	fmt.Println(total)
}
