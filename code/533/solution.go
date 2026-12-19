package main

import (
	"fmt"
	"math"
)

const mod int64 = 1000000000

func solve(n int64) int64 {
	limit := (n - 1) / 2
	composite := make([]bool, limit+1)
	score := make([]float64, limit+1)
	// Index i represents odd prime 2*i+1 in the sieve and exponent 2*i in score.
	for i := int64(1); i <= limit; i++ {
		if composite[i] {
			continue
		}
		p := 2*i + 1
		for j := p * p / 2; j <= limit; j += p {
			composite[j] = true
		}
		weight := math.Log(float64(p))
		for step := i; step <= limit; step *= p {
			for j := step; j <= limit; j += step {
				score[j] += weight
			}
		}
	}
	for step := int64(2); step <= limit; step *= 2 {
		for j := step; j <= limit; j += step {
			score[j] += math.Ln2
		}
	}
	best := int64(1)
	for i := int64(2); i <= limit; i++ {
		if score[i] > score[best] {
			best = i
		}
	}
	for i := int64(1); i <= limit; i++ {
		if i != best && score[best]-score[i] < 1e-6 {
			panic("ambiguous comparison")
		}
	}
	result := int64(8)
	for t := best; t%2 == 0; t /= 2 {
		result = result * 2 % mod
	}
	for i := int64(1); i <= best; i++ {
		if best%i != 0 || composite[i] {
			continue
		}
		p := 2*i + 1
		for step := i; best%step == 0; step *= p {
			result = result * p % mod
		}
	}
	return (result + 1) % mod
}
func main() { fmt.Printf("%09d\n", solve(20000000)) }
