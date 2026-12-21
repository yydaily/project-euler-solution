package main

import (
	"fmt"
)

func solve(index int) string {
	losing := []int64{1}
	a, b := int64(1), int64(1)
	for t := 2; t <= index; t++ {
		losing = losing[:1]
		num, den := int64(0), int64(1)
		j, first := 0, 0
		for i := 0; ; i++ {
			x := losing[i]
			if x*b > a*losing[j] {
				j++
			} else {
				first = i
			}
			if j > 0 && (num == 0 || x*den < num*losing[j-1]) {
				num, den = x, losing[j-1]
			}
			// Later ratios are weighted averages of earlier ones.
			if j > first {
				break
			}
			losing = append(losing, x+losing[j])
		}
		a, b = num, den
	}
	return fmt.Sprintf("%.10f", float64(a)/float64(b))
}

func main() {
	fmt.Println(solve(123456))
}
