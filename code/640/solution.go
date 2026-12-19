package main

import (
	"fmt"
)

func solve(faces int) float64 {
	states := 1 << (2 * faces)
	a, b := make([]float64, states), make([]float64, states)
	for {
		errorBound := 0.0
		for mask := 1; mask < states; mask++ {
			total := 0.0
			for x := 1; x <= faces; x++ {
				for y := 1; y <= faces; y++ {
					total += min(a[mask^(1<<(x-1))], a[mask^(1<<(y-1))], a[mask^(1<<(x+y-1))])
				}
			}
			b[mask] = 1 + total/float64(faces*faces)
			errorBound = max(errorBound, b[mask]-a[mask])
		}
		if errorBound < 1e-11 {
			return b[states-1]
		}
		a, b = b, a
	}
}
func main() { fmt.Printf("%.6f\n", solve(6)) }
