package main

import (
	"fmt"
	"math"
)

func main() {
	const n = 1024
	v := 2 - math.Sqrt((22-5*math.Pi)/3)
	// Both endpoints have speed 3v. Simpson weights alternate between 4 and 2.
	sum := 6 * v
	for i := 1; i < n; i++ {
		t := float64(i) / n
		u := 1 - t
		a := 2 * (1 - v) * t * u
		weight := 2.0
		if i%2 == 1 {
			weight = 4
		}
		sum += weight * 3 * math.Hypot(a+v*t*t, a+v*u*u)
	}
	length := sum / (3 * n)
	fmt.Printf("%.10f\n", 100*(length-math.Pi/2)/(math.Pi/2))
}
