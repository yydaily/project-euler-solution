package main

import (
	"fmt"
	"math"
)

func main() {
	const limit int64 = 1000000000000
	var total int64
	for d := int64(1); ; d += 2 {
		c := d - 2
		// B = c^2 * (A-1) / (8*d), so both bounds constrain the same square.
		bound := min(limit, 1+8*d*limit/(c*c))
		m := (int64(math.Sqrt(float64(bound))) - 1) / (2 * d)
		if m == 0 {
			break
		}
		sum := m * (m + 1) / 2
		squares := m * (m + 1) * (2*m + 1) / 6
		total += m + (d+2)*(d+2)*((d*squares+sum)/2)
	}
	fmt.Println(total)
}
