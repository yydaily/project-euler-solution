package main

import (
	"fmt"
	"math"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func solve(n int) int {
	sf := make([]int, n+1)
	for i := range sf {
		sf[i] = i
	}
	for i := 2; i*i <= n; i++ {
		for j := i * i; j <= n; j += i * i {
			sf[j] = sf[j/(i*i)]
		}
	}
	total := 0
	for u := 1; 4*u*u*u <= n*n; u++ {
		for v := u; ; v++ {
			high := n / (u + v)
			bound := high * u / (u + 2*v)
			d := sf[u] * v
			if d > high*bound {
				break
			}
			if gcd(u, v) != 1 {
				continue
			}
			for r := (d + high - 1) / high; r <= bound; r++ {
				h := gcd(r, d)
				base := d / h * sf[r/h]
				if base > high {
					continue
				}
				low := (u + 2*v) * r
				left := int(math.Sqrt(float64((low - 1) / (u * base))))
				right := int(math.Sqrt(float64(high / base)))
				if base%2 == 1 {
					total += (right+r%2)/2 - (left+r%2)/2
				} else if r%2 == 0 {
					total += right - left
				}
			}
		}
	}
	return total
}

func main() {
	fmt.Println(solve(1000000))
}
