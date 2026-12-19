package main

import (
	"fmt"
	"math"
)

func residue(p, n int64) int64 {
	period := p + 1
	switch p % 13 {
	case 1, 3, 4, 9, 10, 12:
		period = p - 1
	}
	exponent, base := int64(1), int64(2)
	for k := n - 1; k > 0; k >>= 1 {
		if k&1 != 0 {
			exponent = exponent * base % period
		}
		base = base * base % period
	}
	// Maintain consecutive traces V(j) and V(j+1).
	a, b, bit := int64(2), int64(11), int64(1)
	for bit <= exponent {
		bit *= 2
	}
	for bit >>= 1; bit > 0; bit >>= 1 {
		cross := (a*b - 11 + p) % p
		if exponent&bit != 0 {
			a, b = cross, (b*b-2+p)%p
		} else {
			a, b = (a*a-2+p)%p, cross
		}
	}
	inv6 := (p + 1) / 6
	if p%6 == 1 {
		inv6 = (5*p + 1) / 6
	}
	return (a - 5 + p) * inv6 % p
}
func solve(x, y int, n int64) int64 {
	limit := int(math.Sqrt(float64(x + y)))
	small, composite := make([]bool, limit+1), make([]bool, y+1)
	for p := 2; p <= limit; p++ {
		if small[p] {
			continue
		}
		for j := p * p; j <= limit; j += p {
			small[j] = true
		}
		for j := (p - x%p) % p; j <= y; j += p {
			composite[j] = true
		}
	}
	var total int64
	for i, c := range composite {
		if !c {
			total += residue(int64(x+i), n)
		}
	}
	return total
}
func main() { fmt.Println(solve(1000000000, 10000000, 1000000000000000)) }
