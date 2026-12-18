package main

import "fmt"

func probability(size int, calls string) (int64, int64) {
	composite := make([]bool, size+1)
	composite[1] = true
	for p := 2; p*p <= size; p++ {
		if composite[p] {
			continue
		}
		for i := p * p; i <= size; i += p {
			composite[i] = true
		}
	}
	weights := make([]int64, size+1)
	for i := 1; i <= size; i++ {
		weights[i] = 1
	}
	denominator := int64(size)
	for step, call := range calls {
		if step > 0 {
			moved := make([]int64, size+1)
			moved[2] += 2 * weights[1]
			moved[size-1] += 2 * weights[size]
			for i := 2; i < size; i++ {
				moved[i-1] += weights[i]
				moved[i+1] += weights[i]
			}
			weights = moved
			denominator *= 2
		}
		for i := 1; i <= size; i++ {
			if !composite[i] == (call == 'P') {
				weights[i] *= 2
			}
		}
		denominator *= 3
	}
	var numerator int64
	for _, weight := range weights {
		numerator += weight
	}
	a, b := numerator, denominator
	for b != 0 {
		a, b = b, a%b
	}
	return numerator / a, denominator / a
}

func main() { a, b := probability(500, "PPPPNNPPPNPPNPN"); fmt.Printf("%d/%d\n", a, b) }
