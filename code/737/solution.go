package main

import (
	"fmt"
	"math"
)

func solve(loops int) int {
	target := 2 * math.Pi * float64(loops)
	var h, angle, hError, angleError float64
	for i := 1; ; i++ {
		k := float64(i)
		term := 1/k - hError
		updated := h + term
		hError = (updated - h) - term
		h = updated
		if angle+math.Pi/2 > target && angle+math.Acos(math.Sqrt(h/k)/2) > target {
			return i + 1
		}
		z := (1 - h/(4*k)) / ((k+1)*h + 1)
		x := math.Sqrt(z)
		delta := x * (1 + z*(1.0/6+z*3/40))
		if i < 100000 {
			delta = math.Asin(x)
		}
		term = delta - angleError
		updated = angle + term
		angleError = (updated - angle) - term
		angle = updated
	}
}
func main() { fmt.Println(solve(2020)) }
