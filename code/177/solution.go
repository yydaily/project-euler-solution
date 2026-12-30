package main

import (
	"fmt"
	"math"
	"sort"
)

func main() {
	const tolerance = 1e-13
	var logs [180]float64
	for i := 1; i < 180; i++ {
		angle := math.Min(float64(i), float64(180-i))
		logs[i] = math.Log(math.Sin(angle * math.Pi / 180))
	}
	total := 0
	for t := 2; t <= 90; t++ {
		u := 180 - t
		values := make([]float64, 0, (u-1)*(t-1))
		for a := 1; a < u; a++ {
			for b := 1; b < t; b++ {
				values = append(values, (logs[a]-logs[u-a])+(logs[b]-logs[t-b]))
			}
		}
		sort.Float64s(values)

		// Count fixed labelings under the identity and half-turn.
		fixed, start := 0, 0
		for i, value := range values {
			for value-values[start] > tolerance {
				start++
			}
			fixed += 1 + 2*(i-start)
			if math.Abs(2*value) <= tolerance {
				fixed++
			}
		}

		// Reflections and the extra symmetries at a right angle.
		if t%2 == 0 {
			fixed += (u - 1) + (t - 1)
		}
		if t == 90 {
			fixed += 2 + 2*len(values)
			total += fixed / 8
		} else {
			total += fixed / 4
		}
	}
	fmt.Println(total)
}
