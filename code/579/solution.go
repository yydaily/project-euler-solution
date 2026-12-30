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

func contribution(n, w, x, y, z, length int64) int64 {
	const mod = 1000000000
	var total int64
	s := w*w + x*x
	a, b, c := 2*s-length, 2*(x*y-w*z), 2*(x*z+w*y)
	d, e, f := 2*(x*y+w*z), 2*(w*w+y*y)-length, 2*(y*z-w*x)
	g, h, i := 2*(x*z-w*y), 2*(y*z+w*x), 2*(w*w+z*z)-length
	u := abs(a) + abs(b) + abs(c)
	v := abs(d) + abs(e) + abs(f)
	t := abs(g) + abs(h) + abs(i)
	copies := n / max(u, v, t)
	if copies == 0 {
		return 0
	}
	edgeSum := content(a, d, g) + content(b, e, h) + content(c, f, i)
	for k := int64(1); k <= copies; k++ {
		side := k * length
		points := side*side*side + (side+1)*k*edgeSum + 1
		ways := (n + 1 - k*u) * (n + 1 - k*v) * (n + 1 - k*t)
		total = (total + (ways%mod)*(points%mod)) % mod
	}
	return total
}

func solve(n int64) int64 {
	const mod = 1000000000
	var total int64
	bound := int64(math.Sqrt(float64(n)))
	for w := int64(0); w <= bound; w++ {
		for x := (w + 1) % 2; x <= bound; x += 2 {
			for y := x; y <= bound; y += 2 {
				s := w*w + x*x + y*y
				if s+y*y > n {
					break
				}
				common := content(w, x, y)
				for z := y; z <= bound; z += 2 {
					length := s + z*z
					if length > n {
						break
					}
					if gcd(common, z) != 1 {
						continue
					}

					// Proper signed permutations preserve the contribution.
					weight := int64(6)
					if x == z {
						weight = 1
					} else if x == y || y == z {
						weight = 3
					}
					if x > 0 {
						weight *= 2
					}
					if y > 0 {
						weight *= 2
					}
					if z > 0 {
						weight *= 2
					}
					value := contribution(n, w, x, y, z, length)
					if w == 0 {
						weight /= 2
					} else if 0 < x && x < y && y < z {
						weight /= 2
						value += contribution(n, w, x, y, -z, length)
					}
					total = (total + weight*value) % mod
				}
			}
		}
	}
	return total
}

func main() { fmt.Println(solve(5000)) }
