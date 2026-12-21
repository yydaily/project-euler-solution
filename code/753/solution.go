package main

import (
	"fmt"
)

func solve(limit int) int64 {
	composite := make([]bool, limit)
	for p := 2; p*p < limit; p++ {
		if !composite[p] {
			for j := p * p; j < limit; j += p {
				composite[j] = true
			}
		}
	}
	var total int64
	for p := 2; p < limit; p++ {
		if !composite[p] {
			total += int64(p-1) * int64(p-2)
		}
	}
	for b := 1; 27*b*b < 4*limit; b++ {
		t := 27 * b * b
		for a := 2 - b%2; a*a+t < 4*limit; a += 2 {
			p := (a*a + t) / 4
			if a%3 == 0 || composite[p] {
				continue
			}
			trace := a
			if a%3 == 2 {
				trace = -a
			}
			total += int64(trace-6) * int64(p-1)
		}
	}
	return total
}
func main() { fmt.Println(solve(6000000)) }
