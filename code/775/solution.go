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
	volume, area := int64(1), int64(6)
	total := 3*(n%mod)%mod*((n+1)%mod)%mod - area
	for side := int64(1); volume < n; side++ {
		for phase := int64(0); phase < 3 && volume < n; phase++ {
			face := (side + phase/2) * (side + (phase+1)/2)
			t := min(n-volume, face)
			total = (total - (area%mod)*(t%mod) - layer(t)) % mod
			volume += t
			area += 4*side + 2*phase
		}
	}
	return (total + mod) % mod
}
func main() { fmt.Println(solve(10000000000000000)) }
