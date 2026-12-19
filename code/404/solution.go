package main

import (
	"fmt"
	"math"
)

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func count(limit int64) int64 {
	capNorm := int64(math.Sqrt(float64(limit)))
	var total int64
	for m := int64(1); m*m <= capNorm; m++ {
		for n := 1 + m%2; m*m+n*n <= capNorm; n += 2 {
			u, v := m*m-n*n, 2*m*n
			a, b := abs(2*u-v), abs(u+2*v)
			if a >= 2*b || b >= 2*a || a*b > 2*limit {
				continue
			}
			if a%5 == 0 || gcd(m, n) != 1 {
				continue
			}
			total += limit / (a * b / 2)
		}
	}
	return total
}

func main() { fmt.Println(count(100_000_000_000_000_000)) }
