package main

import (
	"fmt"
	"math"
)

const mod int64 = 1234567891

// A pair represents x + y*sqrt(2).
type pair struct{ x, y int64 }

func mul(a, b pair) pair {
	return pair{(a.x*b.x + 2*a.y*b.y) % mod, (a.x*b.y + a.y*b.x) % mod}
}

func power(a pair, e int64) pair {
	result := pair{1, 0}
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			result = mul(result, a)
		}
		a = mul(a, a)
	}
	return result
}

func solve(digits int64) int64 {
	const inv2, inv3 = (mod + 1) / 2, (2*mod + 1) / 3
	m := (power(pair{10, 0}, digits/2).x*inv2 + mod - 1) % mod
	first := (4*m*m%mod + 15*m + 17) % mod * m % mod * inv3 % mod
	root := math.Sqrt(2)
	j := int64((float64(digits)*math.Log(10) - math.Log((4+3*root)/4)) / math.Log(3+2*root))
	p := power(pair{1, 1}, 2*j+1)
	second := (2*p.x + 3*p.y + mod - 5) % mod * inv2 % mod
	return (first + second + mod - 12) % mod
}

func main() {
	fmt.Println(solve(10000000000))
}
