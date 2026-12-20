package main

import (
	"fmt"
	"math"
)

func solve() float64 {
	same := 5.0 / 12
	r := (3 - math.Sqrt(5)) / 2
	extra := 0.25 - 11*r/12 - math.Log(1-r) - math.Log(2)/2
	different := 1.0/3 + 2*extra
	return (same + 2*different) / 12
}
func main() { fmt.Printf("%.10f\n", solve()) }
