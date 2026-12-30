package main

import (
	"fmt"
)

func solve(faces int) float64 {
	states := 1 << (2 * faces)
	value := make([]float64, states)
	for {
		errorBound := 0.0
		for mask := 1; mask < states; mask++ {
			total := 0.0
			for x := 1; x <= faces; x++ {
				vx := value[mask^(1<<(x-1))]
				total += min(vx, value[mask^(1<<(2*x-1))])
				// Swapping the dice leaves all choices unchanged.
				for y := 1; y < x; y++ {
					total += 2 * min(vx, value[mask^(1<<(y-1))], value[mask^(1<<(x+y-1))])
				}
			}
			v := 1 + total/float64(faces*faces)
			errorBound = max(errorBound, v-value[mask])
			value[mask] = v
		}
		if errorBound < 1e-11 {
			return value[states-1]
		}
	}
}
func main() { fmt.Printf("%.6f\n", solve(6)) }
