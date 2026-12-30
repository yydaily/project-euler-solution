package main

import (
	"fmt"
	"math"
	"sort"
)

type pair struct{ x, y int64 }

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func products(factors []pair, start int) []pair {
	// Keep each first factor fixed. Later factors can use either conjugate.
	var values []pair
	for j := start; j < len(factors); j += 2 {
		x, y := factors[j].x, factors[j].y
		for _, v := range values {
			a, b := v.x, v.y
			values = append(values, pair{a*x - b*y, a*y + b*x}, pair{a*x + b*y, b*x - a*y})
		}
		values = append(values, pair{x, y})
	}
	for i, v := range values {
		x, y := abs(v.x), abs(v.y)
		values[i] = pair{max(x, y), min(x, y)}
	}
	return values
}

func main() {
	var factors []pair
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

	right := products(factors, 1)
	sort.Slice(right, func(i, j int) bool {
		return right[i].y*right[j].x < right[j].y*right[i].x
	})
	sums := make([]pair, len(right)+1)
	for i, v := range right {
		sums[i+1] = pair{sums[i].x + v.x, sums[i].y + v.y}
	}
	prefix := func(x, y int64) pair {
		i := sort.Search(len(right), func(i int) bool {
			return right[i].y*x >= right[i].x*y
		})
		return sums[i]
	}

	all := sums[len(right)]
	total := all.y
	for _, v := range products(factors, 0) {
		a, b := v.x, v.y
		total += b
		// Sum |ay-bx| and min(ay+bx, ax-by) across all right products.
		low, high := prefix(a, b), prefix(a+b, a-b)
		total += 2 * a * all.y
		total += 2 * (b*low.x - a*low.y)
		total += (a-b)*(all.x-high.x) - (a+b)*(all.y-high.y)
	}
	fmt.Println(total)
}
