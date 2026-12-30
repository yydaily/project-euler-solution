package main

import (
	"fmt"
	"math"
)

func solve(n int) int64 {
	const mod, inverse144 int64 = 1000000007, 506944448
	root := int(math.Sqrt(float64(n)))
	small := make([]bool, root+1)
	for p := 2; p*p <= root; p++ {
		if !small[p] {
			for j := p * p; j <= root; j += p {
				small[j] = true
			}
		}
	}
	var choices, right [10]int64
	var weight [10][10]int64
	for a := 1; a <= 9; a++ {
		for u := 1; u <= a; u++ {
			if a%u == 0 {
				choices[a]++
			}
		}
	}
	// Scale the probability of an inversion by 144.
	for a := 1; a <= 9; a++ {
		for b := 1; b <= 9; b++ {
			for u := 2; u <= a; u++ {
				for v := 1; v < u; v++ {
					if a%u == 0 && b%v == 0 {
						weight[a][b] += 144 / (choices[a] * choices[b])
					}
				}
			}
		}
	}
	size := max(65536, root)
	composite := make([]bool, size)
	var scaled int64
	for high := n; high > 2; high -= size {
		low := max(2, high-size)
		length := high - low
		clear(composite[:length])
		for p := 2; p*p < high; p++ {
			if small[p] {
				continue
			}
			start := max(p*p-low, (p-low%p)%p)
			for j := start; j < length; j += p {
				composite[j] = true
			}
		}
		for k := length - 1; k >= 0; k-- {
			if composite[k] {
				continue
			}
			for x := low + k; x > 0; x /= 10 {
				d := x % 10
				if d == 0 {
					continue
				}
				for b := 1; b <= 9; b++ {
					scaled += weight[d][b] * right[b]
				}
				right[d]++
			}
		}
	}
	ways := int64(1)
	for d := 1; d <= 9; d++ {
		value := choices[d]
		for count := right[d]; count > 0; count /= 2 {
			if count%2 == 1 {
				ways = ways * value % mod
			}
			value = value * value % mod
		}
	}
	return scaled % mod * ways % mod * inverse144 % mod
}
func main() { fmt.Println(solve(100000000)) }
