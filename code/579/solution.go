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
func content(a, b, c int64) int64 { return gcd(gcd(abs(a), abs(b)), abs(c)) }

func solve(n int64) int64 {
	const mod = 1000000000
	var total int64
	bound := int64(math.Sqrt(float64(n)))
	for w := int64(0); w <= bound; w++ {
		start := -bound + (w+bound+1)%2
		for x := start; x <= bound; x += 2 {
			s := w*w + x*x
			if s > n || (w == 0 && x < 0) {
				continue
			}
			for y := start; y <= bound; y += 2 {
				if s+y*y > n {
					continue
				}
				common := content(w, x, y)
				for z := start; z <= bound; z += 2 {
					length := s + y*y + z*z
					if length > n || gcd(common, abs(z)) != 1 {
						continue
					}
					a, b, c := 2*s-length, 2*(x*y-w*z), 2*(x*z+w*y)
					d, e, f := 2*(x*y+w*z), 2*(w*w+y*y)-length, 2*(y*z-w*x)
					g, h, i := 2*(x*z-w*y), 2*(y*z+w*x), 2*(w*w+z*z)-length
					u := abs(a) + abs(b) + abs(c)
					v := abs(d) + abs(e) + abs(f)
					t := abs(g) + abs(h) + abs(i)
					copies := n / max(u, v, t)
					if copies == 0 {
						continue
					}
					edgeSum := content(a, d, g) + content(b, e, h) + content(c, f, i)
					for k := int64(1); k <= copies; k++ {
						side := k * length
						points := side*side*side + (side+1)*k*edgeSum + 1
						ways := (n + 1 - k*u) * (n + 1 - k*v) * (n + 1 - k*t)
						total = (total + (ways%mod)*(points%mod)) % mod
					}
				}
			}
		}
	}
	return total
}
func main() { fmt.Println(solve(5000)) }
