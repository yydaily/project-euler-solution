package main

import (
	"fmt"
	"math"
)

// Each constant is rounded to 24 places and split at 12. See constants.py.
func difference(n, a, b, m, c, d int64) float64 {
	return float64(n*a-m*c)*1e-12 + float64(n*b-m*d)*1e-24
}
func solve() string {
	const n = 1000000
	x, y := -2.088843015613044, 7.461489285654254
	k := int64(-n*x/math.Log(10)) - 1
	m := int64(math.Round(n * y / (2 * math.Pi)))
	real := difference(k, 2302585092994, 45684017991, n, 2088843015613, 43855957087)
	phase := difference(n, 7461489285654, 254556906117, m, 6283185307179, 586476925287)
	f := 2.0/3 + 2*math.Exp(real)*(x*math.Cos(phase)+y*math.Sin(phase))/(x*x+y*y)
	var answer []byte
	for len(answer) < 8 {
		f *= 10
		digit := int(f)
		f -= float64(digit)
		if digit != 6 {
			answer = append(answer, byte('0'+digit))
		}
	}
	return string(answer)
}

func main() {
	fmt.Println(solve())
}
