package main

import (
	"fmt"
	"math"
)

const scale = 1000000000

func step(value int64) int64 {
	x := float64(value) / scale
	return int64(math.Floor(math.Exp2(30.403243784 - x*x)))
}

func main() {
	// Store u_n in billionths, so equality of states is exact.
	previous := int64(-scale)
	current := step(previous)
	for {
		next := step(current)
		if next == previous {
			break
		}
		previous, current = current, next
	}
	sum := previous + current
	fmt.Printf("%d.%09d\n", sum/scale, sum%scale)
}
