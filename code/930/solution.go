package main

import (
	"fmt"
	"math"
	"strings"
)

func subtotal(cost []float64, weight []int64, counts [][]int64, length, last, copies int, gap float64, ways int64) float64 {
	n := len(cost)
	row := counts[length]
	total := 0.0
	if length > 0 {
		factor := ways * weight[length]
		for s, count := range row {
			if count != 0 {
				total += float64(factor*count) / (gap + cost[s])
			}
		}
	}
	if length+1 == len(weight) {
		return total
	}
	next := counts[length+1]
	for k := last; k <= n/2; k++ {
		for s := range next {
			next[s] = row[(s+n-k)%n]
			if 2*k != n {
				next[s] += row[(s+k)%n]
			}
		}
		count := 1
		if k == last {
			count = copies + 1
		}
		total += subtotal(cost, weight, counts, length+1, k, count, gap+cost[k], ways*int64(length+1)/int64(count))
	}
	return total
}

func solve(maxN, maxM int) float64 {
	if maxM < 2 {
		return 0
	}
	// Sum over all insertions of zero frequencies in the prefix.
	weight := make([]int64, maxM)
	choose := int64((maxM + 1) * maxM / 2)
	for r := range weight {
		weight[r] = int64(r+1) * choose
		choose = choose * int64(maxM-r-1) / int64(r+3)
	}
	total := 0.0
	for n := 2; n <= maxN; n++ {
		cost := make([]float64, n)
		for k := range cost {
			j := k
			if n-k < j {
				j = n - k
			}
			cost[k] = 1 - math.Cos(2*math.Pi*float64(j)/float64(n))
		}
		counts := make([][]int64, maxM)
		for r := range counts {
			counts[r] = make([]int64, n)
		}
		counts[0][0] = 1
		total += subtotal(cost, weight, counts, 0, 1, 0, 0, 1)
	}
	return total
}

func main() {
	fmt.Println(strings.Replace(fmt.Sprintf("%.12e", solve(12, 12)), "e+", "e", 1))
}
