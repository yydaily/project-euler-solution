package main

import (
	"fmt"
	"math"
)

func solve(loops int) int {
	target := 2 * math.Pi * float64(loops)
	const scale = 1 << 20
	var h, angle, hError, angleError float64
	finish := false
	for i := 1; ; {
		// Approximate each odd-sized block by its central angle.
		size := 1
		if !finish {
			size = 2*(i/scale) + 1
		}
		m := float64(i + size/2)
		if i < scale {
			term := 1/m - hError
			updated := h + term
			hError = (updated - h) - term
			h = updated
		} else {
			h = math.Log(m) + 0.5772156649015329 + 0.5/m
		}

		z := (1 - h/(4*m)) / ((m+1)*h + 1)
		increment := float64(size) * math.Asin(math.Sqrt(z))
		if size > 1 && angle+increment+math.Pi/2 >= target-1e-6 {
			finish = true
			continue
		}
		if size == 1 && angle+math.Pi/2 > target && angle+math.Acos(math.Sqrt(h/m)/2) > target {
			return i + 1
		}
		term := increment - angleError
		updated := angle + term
		angleError = (updated - angle) - term
		angle = updated
		i += size
	}
}
func main() { fmt.Println(solve(2020)) }
