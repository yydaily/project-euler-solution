package main

import (
	"fmt"
	"math"
	"sort"
)

type pair struct {
	value float64
	a, b  int
}

func canonical(t, a, b, c, d int) bool {
	u := 180 - t
	angles := [4]int{a, b, c, d}
	mirror := [4]int{u - a, t - d, u - c, t - b}
	// An odd rotation preserves the chosen intersection angle only at 90 degrees.
	step := 2
	if t == 90 {
		step = 1
	}
	for shift := 0; shift < 4; shift += step {
		for _, order := range [][4]int{angles, mirror} {
			for i, angle := range angles {
				other := order[(i+shift)%4]
				if other < angle {
					return false
				}
				if other > angle {
					break
				}
			}
		}
	}
	return true
}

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
		pairs := make([]pair, 0, (u-1)*(t-1))
		for a := 1; a < u; a++ {
			for b := 1; b < t; b++ {
				value := (logs[a] - logs[u-a]) + (logs[b] - logs[t-b])
				pairs = append(pairs, pair{value, a, b})
			}
		}
		sort.Slice(pairs, func(i, j int) bool { return pairs[i].value < pairs[j].value })

		// Both paths from A to C must give the same log(OC/OA).
		start := 0
		for _, p := range pairs {
			for p.value-pairs[start].value > tolerance {
				start++
			}
			for j := start; j < len(pairs) && pairs[j].value-p.value <= tolerance; j++ {
				if canonical(t, p.a, p.b, u-pairs[j].a, t-pairs[j].b) {
					total++
				}
			}
		}
	}
	fmt.Println(total)
}
