package main

import (
	"fmt"
	"math"
)

func perimeter(degrees float64, limit int64) int64 {
	angle := degrees * math.Pi / 180
	root := math.Tan(math.Asin(4*math.Tan(angle)/3) / 4)
	err, area := 1.0, 0.0
	var result int64
	for _, target := range []float64{root, (1 - root) / (1 + root)} {
		var a, b, c, d int64 = 0, 1, 1, 1
		for {
			p, q := a+c, b+d
			if p*p+q*q > limit {
				break
			}
			if float64(p) < target*float64(q) {
				a, b = p, q
			} else {
				c, d = p, q
			}
		}
		for _, pair := range [][2]int64{{a, b}, {c, d}} {
			p, q := pair[0], pair[1]
			if p == 0 || p == q {
				continue
			}
			u, v, w := q*q-p*p, 2*p*q, q*q+p*p
			if w%2 == 0 {
				u, v, w = u/2, v/2, w/2
			}
			scale := limit / w
			delta := math.Abs(math.Atan(1.5*(float64(u)/float64(w))*(float64(v)/float64(w))) - angle)
			size := float64(u) * float64(v) * float64(scale) * float64(scale)
			if delta < err || (delta == err && size > area) {
				err, area = delta, size
				result = (u + v + w) * scale
			}
		}
	}
	return result
}

func solve() int64 {
	var sum int64
	for i := 1; i <= 45000; i++ {
		sum += perimeter(math.Cbrt(float64(i)), 10000000000)
	}
	return sum
}

func main() {
	fmt.Println(solve())
}
