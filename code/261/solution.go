package main

import (
	"fmt"
	"math"
)

func main() {
	const limit = 10000000000
	// Equal indices give exactly k = 2*m*(m+1).
	last := (int64(math.Sqrt(2*limit+1)) - 1) / 2
	sum := 2 * last * (last + 1) * (last + 2) / 3
	pivots := make(map[int64]bool)
	for base := int64(1); base*(4*base+3)*(4*base+3) <= 3*limit; base++ {
		// a[j] = (x_j - 1) / 2 for successive powers of a Pell solution.
		a := [32]int64{0, base, 4 * base * (base + 1)}
		for s := 3; ; s++ {
			a[s] = (4*base+2)*a[s-1] - a[s-2] + 2*base
			if a[s] > 3*limit {
				break
			}
			for i := 1; 2*i < s; i++ {
				k := (a[s] + a[i] - a[s-i]) / 2
				if k <= limit {
					pivots[k] = true
				}
			}
		}
	}
	// Exclude pivots already counted by the equal-index formula.
	for k := range pivots {
		r := int64(math.Sqrt(float64(2*k + 1)))
		if r*r != 2*k+1 {
			sum += k
		}
	}
	fmt.Println(sum)
}
