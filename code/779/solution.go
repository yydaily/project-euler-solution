package main

import (
	"fmt"
)

func solve(limit int) float64 {
	composite := make([]bool, limit+1)
	for p := 2; p*p <= limit; p++ {
		if !composite[p] {
			for j := p * p; j <= limit; j += p {
				composite[j] = true
			}
		}
	}
	weight, total, err := 1.0, 0.0, 0.0
	for p := 2; p <= limit; p++ {
		if composite[p] {
			continue
		}
		x := float64(p)
		term := weight / x / (x - 1) / (x - 1)
		y := term - err
		next := total + y
		err = (next - total) - y
		total = next
		weight -= weight / x
	}
	return total
}
func main() { fmt.Printf("%.12f\n", solve(2000000)) }
