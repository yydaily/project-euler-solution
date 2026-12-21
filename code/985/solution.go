package main

import (
	"fmt"
	"math"
)

func solve(steps int) int {
	scale := 1 << (steps - 1)
	tolerance := math.Pi / (6 * float64(scale))
	a := int(1/(2*math.Cos(math.Pi/3-tolerance)-1)) + 1
	delta := math.Pi/3 - math.Acos(float64(a+1)/float64(2*a))
	if delta >= tolerance || 4*delta < tolerance {
		return -1
	}
	return 3*a + 1
}

func main() {
	fmt.Println(solve(20))
}
