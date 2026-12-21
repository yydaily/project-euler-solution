package main

import (
	"fmt"
	"math"
	"strings"
)

func subtotal(cost []float64, limit, length, last, copies, residue int, gap float64, ways int64) float64 {
	n := len(cost)
	total := 0.0
	if gap > 0 {
		total = float64(ways*int64(length+1)) / (gap + cost[(n-residue)%n])
	}
	if length+1 == limit {
		return total
	}
	for k := last; k < n; k++ {
		count := 1
		if k == last {
			count = copies + 1
		}
		total += subtotal(cost, limit, length+1, k, count, (residue+k)%n, gap+cost[k], ways*int64(length+1)/int64(count))
	}
	return total
}

func solve(maxN, maxM int) float64 {
	total := 0.0
	for n := 2; n <= maxN; n++ {
		cost := make([]float64, n)
		for k := range cost {
			cost[k] = 1 - math.Cos(2*math.Pi*float64(k)/float64(n))
		}
		total += subtotal(cost, maxM, 0, 0, 0, 0, 0, 1)
	}
	return total
}

func main() {
	fmt.Println(strings.Replace(fmt.Sprintf("%.12e", solve(12, 12)), "e+", "e", 1))
}
