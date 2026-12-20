package main

import (
	"fmt"
)

func coinSum(step, modulus int64) int64 {
	var total int64
	for step != 0 {
		total += step
		// The next step is -modulus reduced modulo the old step.
		step, modulus = (step-modulus%step)%step, step
	}
	return total
}
func main() { fmt.Println(coinSum(1504170715041707, 4503599627370517)) }
