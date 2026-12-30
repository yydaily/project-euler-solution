package main

import (
	"fmt"
	"math"
)

func solve(terms, digits int) float64 {
	mean := math.Pi * math.Pi / 12
	ans := 0.75
	tail := float64(digits) + 0.5
	for k := 2; k <= terms; k += 4 {
		t := math.Pi * float64(k)
		product := 1.0
		i := 1
		for ; i <= digits && i <= 128; i++ {
			product *= math.Cos(t / float64(2*i*i))
		}
		// No remaining factor can increase the magnitude.
		if math.Abs(product) < 1e-15 {
			continue
		}
		for ; i <= digits; i++ {
			product *= math.Cos(t / float64(2*i*i))
		}
		product *= math.Exp(-t * t / (24 * tail * tail * tail))
		ans += (math.Sin(t*(mean-0.5)) - math.Sin(t*mean)) * product / t
	}
	return ans
}
func main() { fmt.Printf("%.8f\n", solve(4096, 16384)) }
