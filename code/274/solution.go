package main

import "fmt"

func main() {
	const limit = 10000000
	// Index i represents 2*i+1, so odd multiples are p slots apart.
	composite := make([]bool, limit/2)
	for p := 3; p*p < limit; p += 2 {
		if !composite[p/2] {
			for j := p * p / 2; j < len(composite); j += p {
				composite[j] = true
			}
		}
	}
	// Choose k so that k*p ends in 9.
	multiplier := [10]int{1: 9, 3: 3, 7: 7, 9: 1}
	var sum int64
	for p := 3; p < limit; p += 2 {
		if !composite[p/2] && p != 5 {
			sum += int64((multiplier[p%10]*p + 1) / 10)
		}
	}
	fmt.Println(sum)
}
