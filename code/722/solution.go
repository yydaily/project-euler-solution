package main

import (
	"fmt"
	"math"
	"strings"
)

func solve() float64 {
	t := -math.Log1p(-1.0 / (1 << 25))
	zeta, factorial := 0.0, 1.0
	for j := 32; j >= 1; j-- {
		zeta += 1 / math.Pow(float64(j), 16)
	}
	for i := 2; i <= 15; i++ {
		factorial *= float64(i)
	}
	return factorial * zeta / math.Pow(t, 16)
}
func main() { fmt.Println(strings.ReplaceAll(fmt.Sprintf("%.12e", solve()), "e+", "e")) }
