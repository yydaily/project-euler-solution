package main

import (
	"fmt"
	"math"
)

func solve(n int64) int64 {
	const mod = 1000000007
	r := int64(math.Sqrt(float64(n)))
	size := r + n/(r+1)
	ways, lengths := make([]int64, size+1), make([]int64, size+1)
	for d := r; d >= 2; d-- {
		first := d * d
		if first > r {
			first = size + 1 - n/first
		}
		for i := first; i <= size; i++ {
			x := i
			if i > r {
				x = n / (size + 1 - i)
			}
			y := x / d
			j := y
			if y > r {
				j = size + 1 - n/y
			}
			single := y - d + 1
			ways[i] += single + ways[j]
			lengths[i] += 2*single + ways[j] + lengths[j]
		}
	}
	k := n % mod
	result := k*k + ways[size]%mod*(k+1) - lengths[size]
	return (result%mod + mod) % mod
}
func main() { fmt.Println(solve(10_000_000_000)) }
