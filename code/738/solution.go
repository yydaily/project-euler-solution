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
		for y := d; y <= r/d; y++ {
			single := y - d + 1
			dw := single + ways[y]
			dl := 2*single + ways[y] + lengths[y]
			end := min(r+1, (y+1)*d)
			for i := y * d; i < end; i++ {
				ways[i] += dw
				lengths[i] += dl
			}
		}
		for q := min(size-r, n/(d*d)); q > 0; q-- {
			i := size + 1 - q
			denom := q * d
			y := n / denom
			j := y
			if y > r {
				j = size + 1 - denom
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
