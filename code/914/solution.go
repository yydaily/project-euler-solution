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

func solve() int64 {
	const limit int64 = 1999999999999999999
	center := int64(math.Sqrt(float64(limit) * ((2 - math.Sqrt(2)) / 4)))
	var best int64
	for _, step := range []int64{-1, 1} {
		for n := center; n > 0 && 2*n*n < limit; n += step {
			left := limit - n*n
			m := int64(math.Sqrt(float64(left)))
			for m*m > left {
				m--
			}
			for (m+1)*(m+1) <= left {
				m++
			}
			if (n-center)*step > 2 && n*(m+1-n) <= best {
				break
			}
			if (m+n)%2 == 0 {
				m--
			}
			for n*(m-n) > best {
				if gcd(m, n) == 1 {
					best = n * (m - n)
					break
				}
				m -= 2
			}
		}
	}
	return best
}

func main() {
	fmt.Println(solve())
}
