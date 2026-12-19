package main

import (
	"fmt"
	"math"
)

func pairs(x int64) int64 {
	root := int64(math.Sqrt(float64(x)))
	var total int64
	for i := int64(1); i <= root; i++ {
		total += x / i
	}
	return 2*total - root*root
}
func solve(n int64) int64 {
	root := int(math.Sqrt(float64(n)))
	phi := make([]int32, root+1)
	for i := range phi {
		phi[i] = int32(i)
	}
	for p := 2; p <= root; p++ {
		if phi[p] == int32(p) {
			for j := p; j <= root; j += p {
				phi[j] -= phi[j] / int32(p)
			}
		}
	}
	var last, count, total int64
	for d := int64(1); d <= int64(root); d++ {
		x := n / (d * d)
		if x != last {
			last, count = x, pairs(x)
		}
		total += int64(phi[d]) * count
	}
	return total
}
func main() { fmt.Println(solve(1000000000000000)) }
