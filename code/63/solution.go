package main

import (
	"fmt"
	"math"
)

func main() {
	count := 0
	for base := 1; base <= 9; base++ {
		// base^n >= 10^(n-1) iff n * (1 - log10(base)) <= 1.
		count += int(1 / (1 - math.Log10(float64(base))))
	}
	fmt.Println(count)
}
