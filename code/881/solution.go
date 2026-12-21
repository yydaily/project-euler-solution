package main

import (
	"fmt"
)

var primes = []int64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47}

func search(i, limit int, value int64, row [64]int, degree int, best int64) int64 {
	if row[degree/2] >= 10000 {
		return value
	}
	if i == len(primes) {
		return best
	}
	next := row
	for e := 1; e <= limit && value <= (best-1)/primes[i]; e++ {
		value *= primes[i]
		for j := 0; j <= degree; j++ {
			next[j+e] += row[j]
		}
		best = search(i+1, e, value, next, degree+e, best)
	}
	return best
}

func solve() int64 {
	return search(0, 62, 1, [64]int{1}, 0, 1<<63-1)
}

func main() {
	fmt.Println(solve())
}
