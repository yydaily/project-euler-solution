package main

import (
	"fmt"
)

const mod = 1001001011

func power(a int64, e int) int64 {
	result := int64(1)
	for ; e > 0; e /= 2 {
		if e%2 == 1 {
			result = result * a % mod
		}
		a = a * a % mod
	}
	return result
}
func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

type cycleType struct {
	parts  []int
	low    int
	weight int64
}

func solve(n int) int64 {
	var types []cycleType
	var generate func(int, int, int, int64, []int)
	generate = func(n, start, copies int, z int64, parts []int) {
		if n == 0 {
			low := 32
			for _, x := range parts {
				low = min(low, x&-x)
			}
			types = append(types, cycleType{append([]int(nil), parts...), low, power(z, mod-2)})
			return
		}
		for x := start; x <= n; x++ {
			mult := 1
			if x == start {
				mult = copies + 1
			}
			generate(n-x, x, mult, z*int64(2*x*mult)%mod, append(parts, x))
		}
	}
	generate(n, 1, 0, 1, nil)
	var total int64
	for _, a := range types {
		for _, b := range types {
			exponent := 0
			if a.low == b.low {
				exponent++
			}
			for _, x := range a.parts {
				if x&-x < b.low {
					exponent++
				}
				for _, y := range b.parts {
					exponent += gcd(x, y)
				}
			}
			for _, y := range b.parts {
				if y&-y < a.low {
					exponent++
				}
			}
			total += a.weight * b.weight % mod * power(2, exponent) % mod
		}
	}
	return total % mod
}
func main() { fmt.Println(solve(20)) }
