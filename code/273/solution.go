package main

import (
	"fmt"
	"math"
)

type pair struct{ x, y int64 }

var factors []pair

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func visit(start int, a, b int64) int64 {
	total := min(abs(a), abs(b))
	for i := start; i < len(factors); i++ {
		x, y := factors[i].x, factors[i].y
		total += visit(i+1, a*x-b*y, a*y+b*x)
		total += visit(i+1, a*x+b*y, b*x-a*y)
	}
	return total
}

func main() {
	for p := int64(5); p < 150; p += 4 {
		prime := true
		for d := int64(2); d*d <= p; d++ {
			if p%d == 0 {
				prime = false
				break
			}
		}
		if !prime {
			continue
		}
		for x := int64(1); x*x < p; x++ {
			y := int64(math.Sqrt(float64(p - x*x)))
			if x*x+y*y == p {
				factors = append(factors, pair{x, y})
				break
			}
		}
	}
	// Fix the first factor to remove conjugate duplicates.
	var total int64
	for i, f := range factors {
		total += visit(i+1, f.x, f.y)
	}
	fmt.Println(total)
}
