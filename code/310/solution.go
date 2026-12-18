package main

import (
	"fmt"
	"math"
)

func losing(limit int) int64 {
	size := int(math.Sqrt(float64(limit))) + 1
	grundy, seen := make([]int, limit+1), make([]int, size)
	freq := make([]int64, size)
	freq[0] = 1
	for n := 1; n <= limit; n++ {
		for j := 1; j*j <= n; j++ {
			seen[grundy[n-j*j]] = n
		}
		for seen[grundy[n]] == n {
			grundy[n]++
		}
		freq[grundy[n]]++
	}
	// Burnside's lemma for the six permutations of three heaps.
	var ordered int64
	for x, a := range freq {
		for y, b := range freq {
			if x^y < size {
				ordered += a * b * freq[x^y]
			}
		}
	}
	return (ordered + int64(3*(limit+1)+2)*freq[0]) / 6
}

func main() { fmt.Println(losing(100000)) }
