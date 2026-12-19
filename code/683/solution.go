package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func solve(n int) float64 {
	total := 0.0
	for m := 2; m <= n; m++ {
		mean, derivative := 0.0, 0.0
		for k := 1; k < m; k++ {
			s := math.Sin(math.Pi * float64(k) / float64(m))
			z := 4.0 / 3 * s * s
			inv := 1 / (z * (2 - z))
			mean += inv
			derivative += inv * (inv - 1)
		}
		total += mean + 2*(mean*mean+derivative)
	}
	return total
}
func main() {
	parts := strings.Split(fmt.Sprintf("%.8e", solve(500)), "e")
	e, _ := strconv.Atoi(parts[1])
	fmt.Printf("%se%d\n", parts[0], e)
}
