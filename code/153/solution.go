package main

import (
	"fmt"
	"math"
)

var memo = make(map[int]int64)

// Sum 2a over coprime positive pairs inside the quarter circle.
func primitiveWeight(m int) int64 {
	if value, ok := memo[m]; ok {
		return value
	}
	var total int64
	for b := 1; b*b <= m; b++ {
		a := int64(math.Sqrt(float64(m - b*b)))
		total += a * (a + 1)
	}
	for d := 2; 2*d*d <= m; d++ {
		total -= int64(d) * primitiveWeight(m/(d*d))
	}
	memo[m] = total
	return total
}

// Sum d over all positive pairs (d, k) with d*k <= m.
func divisorSum(m int) int64 {
	root := int64(math.Sqrt(float64(m)))
	var total int64
	for i := int64(1); i <= root; i++ {
		q := int64(m) / i
		total += i*q + (q*(q+1)-root*(root+1))/2
	}
	return total
}

func main() {
	const n = 100000000
	total := divisorSum(n)
	var previous int64
	for left := 2; left <= n; {
		q := n / left
		right := n / q
		current := primitiveWeight(right)
		total += (current - previous) * divisorSum(q)
		previous = current
		left = right + 1
	}
	fmt.Println(total)
}
