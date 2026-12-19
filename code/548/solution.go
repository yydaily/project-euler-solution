package main

import (
	"fmt"
)

const limit int64 = 10000000000000000

var choose [55][55]int64
var shape [55]int

func matches(value int64, degree int) bool {
	need := shape
	for p := int64(2); degree > 0; {
		if degree == 1 {
			for ; p*p <= value; p += 2 {
				if value%p == 0 {
					return false
				}
			}
			return value > 1
		}
		bound := value
		for i := 0; i < degree && bound > 0; i++ {
			bound /= p
		}
		if bound == 0 {
			return false
		}
		e := 0
		for value%p == 0 {
			value /= p
			e++
		}
		if e > 0 {
			need[e]--
			if need[e] < 0 {
				return false
			}
		}
		degree -= e
		if p == 2 {
			p++
		} else {
			p += 2
		}
	}
	return value == 1
}
func search(ways []int64, degree, bound int) int64 {
	var total int64
	for e := 1; e <= bound && degree+e <= 54; e++ {
		next := make([]int64, degree+e+1)
		var value int64
		for k := 1; k <= degree; k++ {
			for t := 0; t <= e; t++ {
				// Place t pure factors and distribute the other copies.
				a, b := choose[k+t][t], choose[k+e-1][e-t]
				if ways[k] > (limit-value)/a/b {
					return total
				}
				term := ways[k] * a * b
				next[k+t] += term
				value += term
			}
		}
		shape[e]++
		if matches(value, degree+e) {
			total += value
		}
		total += search(next, degree+e, e)
		shape[e]--
	}
	return total
}
func solve() int64 {
	for i := 0; i <= 54; i++ {
		choose[i][0], choose[i][i] = 1, 1
		for j := 1; j < i; j++ {
			choose[i][j] = choose[i-1][j-1] + choose[i-1][j]
		}
	}
	total := int64(1)
	for e := 1; e <= 53; e++ {
		ways := make([]int64, e+1)
		for k := 1; k <= e; k++ {
			ways[k] = choose[e-1][k-1]
		}
		shape[e]++
		total += search(ways, e, e)
		shape[e]--
	}
	return total
}
func main() { fmt.Println(solve()) }
