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

func solve(n int) int64 {
	root, limit := int(math.Sqrt(float64(n))), n/3
	counts := make([]int64, limit+1)
	for i := range counts {
		counts[i] = int64(i)
	}
	for p := 2; p <= limit; p++ {
		if counts[p] == int64(p) {
			for i := p; i <= limit; i += p {
				counts[i] -= counts[i] / int64(p)
			}
		}
	}
	for i := range counts {
		counts[i] /= 2
	}
	single := int64(n-1) * int64(n-1) / 4
	for a := 2; a <= root; a++ {
		for b := 1; b < a && a*a+b*b <= n; b++ {
			if gcd(a, b) != 1 {
				continue
			}
			s := a*a + b*b
			single -= int64(n / s)
			if s <= limit {
				counts[s]--
			}
		}
	}
	// Prefix sums let us combine all t with the same floor(n/(s*t)).
	for i := 1; i <= limit; i++ {
		counts[i] += counts[i-1]
	}
	var twice int64
	for s := 3; s <= root; s++ {
		c := counts[s] - counts[s-1]
		bound := n / s
		twice += c * c * int64(bound/s)
		for t := s + 1; t <= bound; {
			q := bound / t
			end := bound / q
			twice += 2 * c * (counts[end] - counts[t-1]) * int64(q)
			t = end + 1
		}
	}

	kernel := make([]int, root+1)
	for i := range kernel {
		kernel[i] = i
	}
	for d := 1; d <= root; d++ {
		for m := 2; d*m*m <= root; m++ {
			kernel[d*m*m] = kernel[d]
		}
	}
	size, index := n/4+1, 0
	head, link, value := make([]int, size), make([]int, size), make([]int, size)
	for s := root; s >= 3; s-- {
		for a := 1; 2*a < s; a++ {
			b := s - a
			r := kernel[a] * kernel[b]
			if r == 1 || gcd(a, b) != 1 {
				continue
			}
			index++
			value[index] = s
			link[index] = head[r]
			head[r] = index
		}
	}

	for d := 1; d <= root/2; d++ {
		for e := d + 1; d*e < size; e++ {
			first := head[d*e]
			if first == 0 {
				continue
			}
			bound := n / value[first]
			for v := 1; e*v*v+d <= bound; v++ {
				if gcd(d, v) != 1 {
					continue
				}
				b := e * v * v
				for u := 1; d*u*u+b <= bound; u++ {
					a := d * u * u
					if gcd(u, e*v) != 1 {
						continue
					}
					t := a + b
					cap := n / t
					for j := first; j != 0; j = link[j] {
						s := value[j]
						if s > t || s > cap {
							break
						}
						twice -= int64(cap / s)
						if s != t {
							twice -= int64(cap / s)
						}
					}
				}
			}
		}
	}
	return single + twice/2
}
func main() { fmt.Println(solve(5000000)) }
