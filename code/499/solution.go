package main

import (
	"fmt"
	"math"
)

func balance(t float64) float64 {
	// Scaled difference, with Expm1 preserving small terms.
	value := -math.Expm1(-15*t) / t
	u := t
	for i := 0; i < 100; i++ {
		value += math.Expm1(-u) / (2 * u)
		u *= 2
	}
	return value
}
func main() {
	lo, hi := 1e-9, 4e-9
	for i := 0; i < 40; i++ {
		mid := (lo + hi) / 2
		if balance(mid) < 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	// Widen the bracket and check the signs away from rounding noise.
	lo -= 1e-18
	hi += 1e-18
	if !(balance(lo) < -1e-11 && balance(hi) > 1e-11) {
		panic("uncertain root bracket")
	}
	lower := -math.Expm1(-lo * (1e9 - 14))
	upper := -math.Expm1(-hi * (1e9 - 1))
	if math.Round(lower*1e7) != math.Round(upper*1e7) {
		panic("ruin bounds too wide")
	}
	fmt.Printf("%.7f\n", lower)
}
