package main

import "fmt"

func main() {
	const limit = 10000000
	composite := make([]bool, limit)
	for p := 2; p*p < limit; p++ {
		if !composite[p] {
			for j := p * p; j < limit; j += p {
				composite[j] = true
			}
		}
	}
	// Choose k so that k*p ends in 9.
	multiplier := [10]int{1: 9, 3: 3, 7: 7, 9: 1}
	var sum int64
	for p := 3; p < limit; p += 2 {
		if !composite[p] && p != 5 {
			sum += int64((multiplier[p%10]*p + 1) / 10)
		}
	}
	fmt.Println(sum)
}
