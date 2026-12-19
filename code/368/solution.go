package main

import (
	"fmt"
	"math"
)

func main() {
	const order = 10
	// State d ends in one d, state 10+d ends in two copies.
	var moment [20][order + 1]float64
	for s := range moment {
		moment[s][0] = 100
		if s < 10 {
			moment[s][0] = 110
		}
	}
	for k := 1; k <= order; k++ {
		scale := math.Pow10(-k - 1)
		var base, values [20]float64
		for s := range base {
			for d := 0; d < 10; d++ {
				if s == 10+d {
					continue
				}
				next := d
				if s == d {
					next += 10
				}
				choose := 1
				for j := 0; j < k; j++ {
					base[s] += float64(choose) * math.Pow(float64(d), float64(k-j)) * moment[next][j]
					choose = choose * (k - j) / (j + 1)
				}
			}
			base[s] *= scale
		}
		// Only the degree-k term is unknown. The contraction factor is <= 0.1.
		for step := 0; step < 20; step++ {
			sum := 0.0
			for _, v := range values[:10] {
				sum += v
			}
			old := values
			for s := range values {
				tail := sum - old[s%10]
				if s < 10 {
					tail += old[s+10]
				}
				values[s] = base[s] + scale*tail
			}
		}
		for s, v := range values {
			moment[s][k] = v
		}
	}

	sum := 0.0
	for n := 1; n < 100; n++ {
		sum += 1 / float64(n)
	}
	for n := 100; n < 1000; n++ {
		if n%111 == 0 {
			continue
		}
		state := n % 10
		if n%10 == n/10%10 {
			state += 10
		}
		value := 0.0
		for k := order; k >= 0; k-- {
			value = (moment[state][k] - value) / float64(n)
		}
		sum += value
	}
	fmt.Printf("%.10f\n", sum)
}
