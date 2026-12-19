package main

import (
	"fmt"
	"math"
)

var primes = []int64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47}

// https://11011110.github.io/blog/2007/03/23/smooth-pairs.html
const bound int64 = 1109496723125

func smooth(n int64) bool {
	for _, p := range primes {
		for n%p == 0 {
			n /= p
		}
	}
	return n == 1
}

func solve() int64 {
	products := []int64{1}
	for _, p := range primes {
		for _, d := range products {
			products = append(products, p*d)
		}
	}
	var total int64
	count := 0
	for _, d := range products[1:] {
		root := int64(math.Sqrt(float64(d)))
		for root*root > d {
			root--
		}
		for (root+1)*(root+1) <= d {
			root++
		}
		var a, m, den, prev, x int64 = root, 0, 1, 0, 1
		positive := false
		for a <= (2*bound+1-prev)/x {
			prev, x = x, a*x+prev
			m = den*a - m
			den = (d - m*m) / den
			if positive && den == 1 && x%2 == 1 {
				n := x / 2
				if smooth(n) && smooth(n+1) {
					total += n
					count++
				}
			}
			positive = !positive
			a = (root + m) / den
		}
	}
	if count != 1502 {
		panic("incomplete enumeration")
	}
	return total
}
func main() { fmt.Println(solve()) }
