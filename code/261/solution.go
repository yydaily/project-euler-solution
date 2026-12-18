package main

import "fmt"

func main() {
	const limit = 10000000000
	pivots := make(map[int64]bool)
	for base := int64(1); 2*base*(base+1) <= limit; base++ {
		// a[j] = (x_j - 1) / 2 for successive powers of a Pell solution.
		a := [32]int64{0, base}
		for s := 2; ; s++ {
			a[s] = (4*base+2)*a[s-1] - a[s-2] + 2*base
			if a[s] > 3*limit {
				break
			}
			for i := 1; i <= s/2; i++ {
				k := (a[s] + a[i] - a[s-i]) / 2
				if k <= limit {
					pivots[k] = true
				}
			}
		}
	}
	var sum int64
	for k := range pivots {
		sum += k
	}
	fmt.Println(sum)
}
