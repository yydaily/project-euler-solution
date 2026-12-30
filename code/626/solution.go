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
	powers := make([]int64, n*n+2*n+1)
	powers[0] = 1
	for i := 1; i < len(powers); i++ {
		powers[i] = 2 * powers[i-1] % mod
	}
	var total int64
	for i, a := range types {
		cells := make([]int, n+1)
		for y := 1; y <= n; y++ {
			for _, x := range a.parts {
				cells[y] += gcd(x, y)
			}
		}

		// Swapping row and column types preserves the contribution.
		for j, b := range types[:i+1] {
			exponent := 0
			if a.low == b.low {
				exponent++
			}
			for _, x := range a.parts {
				if x&-x < b.low {
					exponent++
				}
			}
			for _, y := range b.parts {
				exponent += cells[y]
				if y&-y < a.low {
					exponent++
				}
			}
			term := a.weight * b.weight % mod * powers[exponent] % mod
			if i != j {
				term *= 2
			}
			total += term
		}
	}
	return total % mod
}
func main() { fmt.Println(solve(20)) }
