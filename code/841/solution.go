package main

import (
	"fmt"
	"math"
)

func endpoint(y, h float64) float64 {
	// y = tan(x)^2, h = (pi/p)^2.
	third := 2 + y*(8+6*y)
	fifth := 16 + y*(136+y*(240+120*y))
	return 1 + y - h*(third/12-h*fifth/120)
}

func area(p, q int) float64 {
	t := math.Pi / float64(p)
	if p >= 100000 && 5*q <= 2*p {
		z := math.Tan(float64(q) * t)
		start := endpoint(0, t*t)
		if q%2 == 0 {
			start = -start
		}
		return math.Pi / 2 * (endpoint(z*z, t*t) + start)
	}
	scale := 2 * math.Sin(t) * math.Sin(t)
	sum, err := 0.0, 0.0
	if q%2 == 1 {
		sum = math.Tan(t)
	}
	for k := q; k >= 2; k -= 2 {
		term := scale * math.Tan(float64(k-1)*t) / (math.Cos(float64(k)*t) * math.Cos(float64(k-2)*t))
		y := term - err
		next := sum + y
		err = (next - sum) - y
		sum = next
	}
	return float64(p) * sum
}

func solve() string {
	total := 0.0
	a, b := 1, 2
	for n := 3; n <= 34; n++ {
		total += area(a+b, a)
		a, b = b, a+b
	}
	return fmt.Sprintf("%.10f", total)
}

func main() {
	fmt.Println(solve())
}
