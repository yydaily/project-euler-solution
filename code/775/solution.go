package main

import (
	"fmt"
	"math"
)

func layer(t int64) int64 {
	k := int64(math.Sqrt(float64(t)))
	r := t - k*k
	return k*(8*k*k+3*k+1)/3 + 2*((2*k+1)*r+max(0, r-k))
}
func solve(n int64) int64 {
	const mod int64 = 1000000007
	side, high := int64(0), n+1
	for high-side > 1 {
		mid := (side + high) / 2
		if mid <= n/mid/mid {
			side = mid
		} else {
			high = mid
		}
	}
	// Sum of minimum areas for all volumes through side^3.
	sum := (108*side + 15) % mod
	sum = (sum*side + 40) % mod
	sum = (sum*side + 15) % mod
	sum = (sum*side + 2) % mod
	sum = sum * side % mod * 233333335 % mod
	total := 3*(n%mod)%mod*((n+1)%mod)%mod - sum
	volume, area := side*side*side, 6*side*side
	for phase := int64(0); phase < 3 && volume < n; phase++ {
		face := (side + phase/2) * (side + (phase+1)/2)
		t := min(n-volume, face)
		total = (total - (area%mod)*(t%mod) - layer(t)) % mod
		volume += t
		area += 4*side + 2*phase
	}
	return (total + mod) % mod
}
func main() { fmt.Println(solve(10000000000000000)) }
